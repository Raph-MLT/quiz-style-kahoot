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
