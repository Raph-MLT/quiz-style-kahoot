package game

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"strings"
	"testing"
)

// R1 : le code fait 6 caractères, pris dans l'alphabet sans caractères ambigus.
// Alphabet (index → caractère), écrit à la main d'après la règle :
//
//	0..7  → 2 3 4 5 6 7 8 9
//	8..30 → A B C D E F G H J K M N P Q R S T U V W X Y Z
//
// Chaque octet lu donne le caractère d'index (octet % 31).
func TestNewCode_R1_FixedBytes(t *testing.T) {
	tests := []struct {
		name  string
		bytes []byte
		want  string
	}{
		{"octets 0..5", []byte{0, 1, 2, 3, 4, 5}, "234567"},
		{"zéros (minimum)", []byte{0, 0, 0, 0, 0, 0}, "222222"},
		{"30 = dernier index = Z", []byte{30, 30, 30, 30, 30, 30}, "ZZZZZZ"},
		{"31 repart au début (31 % 31 = 0)", []byte{31, 31, 31, 31, 31, 31}, "222222"},
		{"255 = maximum d'un octet (255 % 31 = 7)", []byte{255, 255, 255, 255, 255, 255}, "999999"},
		{"mélange (8→A, 16→J, 29→Y, 7→9, 0→2, 30→Z)", []byte{8, 16, 29, 7, 0, 30}, "AJY92Z"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewCode(bytes.NewReader(tc.bytes))
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if got != tc.want {
				t.Errorf("NewCode = %q, want %q", got, tc.want)
			}
		})
	}
}

// R1 : l'alphabet contient 8 chiffres + 23 lettres = 31 caractères, et aucun de 0 O 1 I L.
func TestCodeAlphabet_R1_NoAmbiguousChars(t *testing.T) {
	if got, want := len(codeAlphabet), 31; got != want {
		t.Errorf("len(codeAlphabet) = %d, want %d", got, want)
	}
	for _, c := range "0O1IL" {
		if strings.ContainsRune(codeAlphabet, c) {
			t.Errorf("codeAlphabet contient le caractère ambigu %q", c)
		}
	}
}

// R1 : avec la vraie source aléatoire, chaque code fait 6 caractères pris dans l'alphabet.
func TestNewCode_R1_CryptoRand(t *testing.T) {
	for i := 0; i < 1000; i++ {
		code, err := NewCode(rand.Reader)
		if err != nil {
			t.Fatalf("erreur inattendue : %v", err)
		}
		if len(code) != 6 {
			t.Fatalf("len(%q) = %d, want 6", code, len(code))
		}
		for _, c := range code {
			if !strings.ContainsRune(codeAlphabet, c) {
				t.Fatalf("code %q contient %q, hors alphabet", code, c)
			}
		}
	}
}

// errReader est une source aléatoire en panne : elle renvoie toujours errBoom.
type errReader struct{}

var errBoom = errors.New("source en panne")

func (errReader) Read([]byte) (int, error) { return 0, errBoom }

// R1 : si la source aléatoire échoue, on renvoie une erreur et aucun code.
func TestNewCode_R1_SourceFails(t *testing.T) {
	tests := []struct {
		name string
		src  io.Reader
	}{
		{"source en panne", errReader{}},
		{"source vide", bytes.NewReader(nil)},
		{"source trop courte (3 octets sur 6)", bytes.NewReader([]byte{1, 2, 3})},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewCode(tc.src)
			if err == nil {
				t.Fatalf("err = nil, want une erreur")
			}
			if got != "" {
				t.Errorf("NewCode = %q, want \"\" en cas d'erreur", got)
			}
		})
	}
	// Pour la source en panne, l'erreur d'origine doit être conservée.
	if _, err := NewCode(errReader{}); !errors.Is(err, errBoom) {
		t.Errorf("err = %v, want errors.Is(err, errBoom)", err)
	}
}

// attemptsSource fournit n essais : l'essai k donne 6 octets valant k,
// donc le code "caractère d'index k" répété 6 fois.
func attemptsSource(n int) io.Reader {
	var b []byte
	for k := 0; k < n; k++ {
		b = append(b, bytes.Repeat([]byte{byte(k)}, 6)...)
	}
	return bytes.NewReader(b)
}

// R2 : le code est unique ; on regénère en cas de collision ; 11 essais au maximum
// (10 collisions puis un dernier essai), ensuite ErrTooManyCollisions.
// Codes par essai, écrits à la main : 0→222222 1→333333 2→444444 3→555555 4→666666
// 5→777777 6→888888 7→999999 8→AAAAAA 9→BBBBBB 10→CCCCCC 11→DDDDDD
func TestUniqueCode_R2(t *testing.T) {
	first10 := []string{"222222", "333333", "444444", "555555", "666666",
		"777777", "888888", "999999", "AAAAAA", "BBBBBB"}
	tests := []struct {
		name      string
		taken     []string
		attempts  int // nombre d'essais disponibles dans la source
		want      string
		wantErr   error
		wantCalls int
	}{
		{"aucune collision", nil, 12, "222222", nil, 1},
		{"1 collision", []string{"222222"}, 12, "333333", nil, 2},
		{"10 collisions puis libre au 11e essai", first10, 12, "CCCCCC", nil, 11},
		{"11 collisions : erreur, pas de 12e essai", append(first10, "CCCCCC"), 12, "", ErrTooManyCollisions, 11},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			takenSet := map[string]bool{}
			for _, c := range tc.taken {
				takenSet[c] = true
			}
			calls := 0
			exists := func(code string) bool { calls++; return takenSet[code] }

			got, err := UniqueCode(attemptsSource(tc.attempts), exists)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("UniqueCode = %q, want %q", got, tc.want)
			}
			if calls != tc.wantCalls {
				t.Errorf("exists appelé %d fois, want %d", calls, tc.wantCalls)
			}
		})
	}
}

// R2 : si la source tombe en panne, on renvoie son erreur sans consulter exists.
func TestUniqueCode_R2_SourceFails(t *testing.T) {
	calls := 0
	exists := func(string) bool { calls++; return false }
	got, err := UniqueCode(errReader{}, exists)
	if !errors.Is(err, errBoom) {
		t.Errorf("err = %v, want errBoom", err)
	}
	if got != "" {
		t.Errorf("UniqueCode = %q, want \"\"", got)
	}
	if calls != 0 {
		t.Errorf("exists appelé %d fois, want 0", calls)
	}
}

// R6 : le code est insensible à la casse et aux espaces autour.
func TestNormalizeCode_R6(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"exemple de la règle", " ab3x9k ", "AB3X9K"},
		{"déjà propre", "AB3X9K", "AB3X9K"},
		{"casse mélangée", "Ab3X9k", "AB3X9K"},
		{"tabulation et retour à la ligne", "\tab3x9k\n", "AB3X9K"},
		{"vide", "", ""},
		{"espaces seuls", "   ", ""},
		{"espace au milieu gardé", "ab 3x9k", "AB 3X9K"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeCode(tc.in); got != tc.want {
				t.Errorf("NormalizeCode(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
