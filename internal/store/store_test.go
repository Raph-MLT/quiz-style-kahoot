package store

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"quiz/internal/game"
)

var questions = []game.Question{
	{Text: "2 + 2 ?", Choices: []string{"3", "4"}, Answer: 1},
}

// seq renvoie les octets from, from+1, …, from+n-1.
func seq(from, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(from + i)
	}
	return b
}

// R1 à R4 : Create lit 6 octets pour le code, puis 16 pour le token hôte.
// Octets 0..5 → code "234567" ; octets 0x10..0x1f → token "101112…1f" (calculés à la main).
func TestCreate_R1_R3_R4(t *testing.T) {
	src := bytes.NewReader(append(seq(0, 6), seq(0x10, 16)...))
	s := New(src)
	code, host, err := s.Create(questions)
	if err != nil {
		t.Fatalf("Create err = %v", err)
	}
	if code != "234567" {
		t.Errorf("code = %q, want %q", code, "234567")
	}
	if want := "101112131415161718191a1b1c1d1e1f"; host != want {
		t.Errorf("host token = %q, want %q", host, want)
	}
	var state game.State
	if err := s.With(code, func(g *game.Game) error { state = g.State(); return nil }); err != nil {
		t.Fatalf("With err = %v", err)
	}
	if state != game.Lobby {
		t.Errorf("State() = %v, want %v", state, game.Lobby)
	}
}

// R2 : un code déjà utilisé par une partie existante est regénéré.
// 2e partie : octets 0..5 (= "234567", collision), puis 8×6 → "AAAAAA", puis 16 octets de token.
func TestCreate_R2_Collision(t *testing.T) {
	var b []byte
	b = append(b, seq(0, 6)...)                  // partie 1 : code 234567
	b = append(b, seq(0x10, 16)...)              // partie 1 : token
	b = append(b, seq(0, 6)...)                  // partie 2 : collision
	b = append(b, bytes.Repeat([]byte{8}, 6)...) // partie 2 : AAAAAA
	b = append(b, seq(0x20, 16)...)              // partie 2 : token
	s := New(bytes.NewReader(b))
	c1, _, err1 := s.Create(questions)
	c2, _, err2 := s.Create(questions)
	if err1 != nil || err2 != nil {
		t.Fatalf("Create err = %v, %v", err1, err2)
	}
	if c1 != "234567" || c2 != "AAAAAA" {
		t.Errorf("codes = %q, %q ; want %q, %q", c1, c2, "234567", "AAAAAA")
	}
	if got := s.Count(); got != 2 {
		t.Errorf("Count() = %d, want 2", got)
	}
}

// R2 : 11 collisions d'affilée → ErrTooManyCollisions, aucune partie ajoutée.
func TestCreate_R2_TooManyCollisions(t *testing.T) {
	b := append(seq(0, 6), seq(0x10, 16)...)
	for i := 0; i < 12; i++ {
		b = append(b, seq(0, 6)...) // toujours 234567
	}
	s := New(bytes.NewReader(b))
	if _, _, err := s.Create(questions); err != nil {
		t.Fatalf("1re partie err = %v", err)
	}
	if _, _, err := s.Create(questions); !errors.Is(err, game.ErrTooManyCollisions) {
		t.Errorf("err = %v, want %v", err, game.ErrTooManyCollisions)
	}
	if got := s.Count(); got != 1 {
		t.Errorf("Count() = %d, want 1", got)
	}
}

// R3 : le token hôte permet de démarrer ; un token joueur non.
func TestCreate_R3_HostToken(t *testing.T) {
	s := New(rand.Reader)
	code, host, _ := s.Create(questions)
	_, playerTok, err := s.Join(code, "Raph")
	if err != nil {
		t.Fatalf("Join err = %v", err)
	}
	start := func(tok string) error {
		return s.With(code, func(g *game.Game) error { return g.Start(tok) })
	}
	if err := start(playerTok); !errors.Is(err, game.ErrNotHost) {
		t.Errorf("Start(token joueur) err = %v, want %v", err, game.ErrNotHost)
	}
	if err := start(host); err != nil {
		t.Errorf("Start(token hôte) err = %v, want nil", err)
	}
}

// R5 + R6 : code inconnu → ErrGameNotFound ; le code est normalisé (casse, espaces autour).
func TestJoin_R5_R6(t *testing.T) {
	s := New(rand.Reader)
	code, _, _ := s.Create(questions)
	lower := "  " + strings.ToLower(code) + "\t"
	tests := []struct {
		name     string
		code     string
		wantErr  error
		wantCode string
	}{
		{"R5 : code exact", code, nil, code},
		{"R6 : minuscules + espaces autour", lower, nil, code},
		{"R5 : code inconnu", "ZZZZZZ", ErrGameNotFound, ""},
		{"R5 : code vide", "", ErrGameNotFound, ""},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotCode, tok, err := s.Join(tc.code, fmt.Sprintf("joueur%d", i))
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Join err = %v, want %v", err, tc.wantErr)
			}
			if gotCode != tc.wantCode {
				t.Errorf("code = %q, want %q", gotCode, tc.wantCode)
			}
			if (tc.wantErr == nil) != (tok != "") {
				t.Errorf("token = %q avec err = %v", tok, err)
			}
		})
	}
}

// R5 : With sur un code inconnu → ErrGameNotFound, et la fonction n'est pas appelée.
func TestWith_R5_NotFound(t *testing.T) {
	s := New(rand.Reader)
	called := false
	err := s.With("ZZZZZZ", func(*game.Game) error { called = true; return nil })
	if !errors.Is(err, ErrGameNotFound) {
		t.Errorf("err = %v, want %v", err, ErrGameNotFound)
	}
	if called {
		t.Error("fn appelée pour une partie inconnue")
	}
}

// R11 : 50 joueurs rejoignent EN MÊME TEMPS avec le même pseudo (casse variable) :
// un seul réussit, les 49 autres reçoivent ErrPseudoTaken. À lancer avec -race.
func TestJoin_R11_ConcurrentSamePseudo(t *testing.T) {
	s := New(rand.Reader)
	code, _, _ := s.Create(questions)
	const n = 50
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			pseudo := "Raph"
			if i%2 == 0 {
				pseudo = "rAPH"
			}
			_, _, errs[i] = s.Join(code, pseudo)
		}(i)
	}
	wg.Wait()
	ok, taken := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, game.ErrPseudoTaken):
			taken++
		default:
			t.Errorf("erreur inattendue : %v", err)
		}
	}
	if ok != 1 || taken != n-1 {
		t.Errorf("réussites = %d, pris = %d ; want 1, %d", ok, taken, n-1)
	}
	var count int
	_ = s.With(code, func(g *game.Game) error { count = g.PlayerCount(); return nil })
	if count != 1 {
		t.Errorf("PlayerCount() = %d, want 1", count)
	}
}

// R11 (bis) : 50 pseudos différents en même temps : aucun joueur perdu.
func TestJoin_R11_ConcurrentDistinct(t *testing.T) {
	s := New(rand.Reader)
	code, _, _ := s.Create(questions)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, _, err := s.Join(code, fmt.Sprintf("p%d", i)); err != nil {
				t.Errorf("Join(p%d) err = %v", i, err)
			}
		}(i)
	}
	wg.Wait()
	var count int
	_ = s.With(code, func(g *game.Game) error { count = g.PlayerCount(); return nil })
	if count != 50 {
		t.Errorf("PlayerCount() = %d, want 50", count)
	}
}

// R2 + R11 : 50 parties créées en même temps ont 50 codes différents.
func TestCreate_R11_ConcurrentCodesUnique(t *testing.T) {
	s := New(rand.Reader)
	codes := make([]string, 50)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			codes[i], _, _ = s.Create(questions)
		}(i)
	}
	wg.Wait()
	seen := map[string]bool{}
	for _, c := range codes {
		if c == "" || seen[c] {
			t.Fatalf("code vide ou en double : %q", c)
		}
		seen[c] = true
	}
	if got := s.Count(); got != 50 {
		t.Errorf("Count() = %d, want 50", got)
	}
}
