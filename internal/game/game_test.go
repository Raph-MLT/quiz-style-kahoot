package game

import (
	"crypto/rand"
	"errors"
	"slices"
	"strings"
	"testing"
)

// newGameWith crée une partie en Lobby où les pseudos donnés ont déjà rejoint.
func newGameWith(t *testing.T, pseudos ...string) *Game {
	t.Helper()
	g := NewGame("AB3X9K")
	for _, p := range pseudos {
		if _, err := g.Join(p, rand.Reader); err != nil {
			t.Fatalf("Join(%q) : erreur inattendue %v", p, err)
		}
	}
	return g
}

// R4 : une nouvelle partie est dans l'état Lobby, garde son code et n'a aucun joueur.
func TestNewGame_R4(t *testing.T) {
	g := NewGame("AB3X9K")

	if got, want := g.State(), Lobby; got != want {
		t.Errorf("State() = %v, want %v", got, want)
	}
	if got, want := g.Code(), "AB3X9K"; got != want {
		t.Errorf("Code() = %q, want %q", got, want)
	}
	if got, want := g.PlayerCount(), 0; got != want {
		t.Errorf("PlayerCount() = %d, want %d", got, want)
	}
}

// R5 : on rejoint une partie avec un pseudo ; les joueurs sont gardés dans l'ordre d'arrivée.
func TestJoin_R5(t *testing.T) {
	tests := []struct {
		name    string
		pseudos []string
		want    []string
	}{
		{"un joueur", []string{"Raph"}, []string{"Raph"}},
		{"deux joueurs, ordre d'arrivée", []string{"Raph", "Léa"}, []string{"Raph", "Léa"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGame("AB3X9K")
			for _, p := range tc.pseudos {
				if _, err := g.Join(p, rand.Reader); err != nil {
					t.Fatalf("Join(%q) : erreur inattendue %v", p, err)
				}
			}
			if got, want := g.PlayerCount(), len(tc.want); got != want {
				t.Errorf("PlayerCount() = %d, want %d", got, want)
			}
			if got := g.Players(); !slices.Equal(got, tc.want) {
				t.Errorf("Players() = %q, want %q", got, tc.want)
			}
		})
	}
}

// R5 : rejoindre la partie A ne change pas la partie B.
func TestJoin_R5_GamesAreIndependent(t *testing.T) {
	a, b := NewGame("AAAAAA"), NewGame("BBBBBB")
	if _, err := a.Join("Raph", rand.Reader); err != nil {
		t.Fatalf("Join : erreur inattendue %v", err)
	}
	if got, want := b.PlayerCount(), 0; got != want {
		t.Errorf("B.PlayerCount() = %d, want %d", got, want)
	}
	if got, want := a.PlayerCount(), 1; got != want {
		t.Errorf("A.PlayerCount() = %d, want %d", got, want)
	}
}

// R5 (protection) : modifier la liste reçue de Players() ne doit pas modifier la partie.
func TestPlayers_R5_ReturnsCopy(t *testing.T) {
	g := NewGame("AB3X9K")
	if _, err := g.Join("Raph", rand.Reader); err != nil {
		t.Fatalf("Join : erreur inattendue %v", err)
	}
	p := g.Players()
	p[0] = "Pirate"
	if got, want := g.Players(), []string{"Raph"}; !slices.Equal(got, want) {
		t.Errorf("Players() = %q, want %q", got, want)
	}
}

// R7 : pseudo nettoyé (espaces autour retirés), puis 1 à 20 caractères, sinon ErrInvalidPseudo.
// Chaque cas part d'une partie qui contient déjà "Zoé" : après un refus, elle doit rester seule.
func TestJoin_R7_PseudoValidation(t *testing.T) {
	letters20 := "abcdefghijklmnopqrst" // 20 lettres comptées à la main
	tests := []struct {
		name        string
		pseudo      string
		wantErr     error
		wantPlayers []string
	}{
		{"normal", "Raph", nil, []string{"Zoé", "Raph"}},
		{"espaces autour retirés", "  Raph  ", nil, []string{"Zoé", "Raph"}},
		{"espace au milieu gardé", "Raph M", nil, []string{"Zoé", "Raph M"}},
		{"1 caractère (minimum)", "A", nil, []string{"Zoé", "A"}},
		{"20 caractères (maximum)", letters20, nil, []string{"Zoé", letters20}},
		{"21 caractères (maximum + 1)", letters20 + "u", ErrInvalidPseudo, []string{"Zoé"}},
		{"20 caractères + espaces autour", "  " + letters20 + "  ", nil, []string{"Zoé", letters20}},
		{"20 é (20 caractères, 40 octets)", strings.Repeat("é", 20), nil, []string{"Zoé", strings.Repeat("é", 20)}},
		{"21 é", strings.Repeat("é", 21), ErrInvalidPseudo, []string{"Zoé"}},
		{"vide", "", ErrInvalidPseudo, []string{"Zoé"}},
		{"espaces seuls", "   ", ErrInvalidPseudo, []string{"Zoé"}},
		{"tabulation et retour à la ligne seuls", "\t\n", ErrInvalidPseudo, []string{"Zoé"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newGameWith(t, "Zoé")
			_, err := g.Join(tc.pseudo, rand.Reader)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Join(%q) err = %v, want %v", tc.pseudo, err, tc.wantErr)
			}
			if got := g.Players(); !slices.Equal(got, tc.wantPlayers) {
				t.Errorf("Players() = %q, want %q", got, tc.wantPlayers)
			}
		})
	}
}

// R8 : pseudo unique dans la partie, sans tenir compte de la casse, sinon ErrPseudoTaken.
func TestJoin_R8_PseudoTaken(t *testing.T) {
	tests := []struct {
		name        string
		existing    []string
		pseudo      string
		wantErr     error
		wantPlayers []string
	}{
		{"identique", []string{"Raph"}, "Raph", ErrPseudoTaken, []string{"Raph"}},
		{"minuscules", []string{"Raph"}, "raph", ErrPseudoTaken, []string{"Raph"}},
		{"majuscules", []string{"Raph"}, "RAPH", ErrPseudoTaken, []string{"Raph"}},
		{"nettoyé avant comparaison", []string{"Raph"}, "  raph  ", ErrPseudoTaken, []string{"Raph"}},
		{"accent en majuscule", []string{"Zoé"}, "ZOÉ", ErrPseudoTaken, []string{"Zoé"}},
		{"doublon pas en 1re position", []string{"Léa", "Raph"}, "raph", ErrPseudoTaken, []string{"Léa", "Raph"}},
		{"pseudo différent", []string{"Raph"}, "Raph2", nil, []string{"Raph", "Raph2"}},
		{"espace au milieu = différent", []string{"Raph"}, "Raph M", nil, []string{"Raph", "Raph M"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newGameWith(t, tc.existing...)
			_, err := g.Join(tc.pseudo, rand.Reader)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Join(%q) err = %v, want %v", tc.pseudo, err, tc.wantErr)
			}
			if got := g.Players(); !slices.Equal(got, tc.wantPlayers) {
				t.Errorf("Players() = %q, want %q", got, tc.wantPlayers)
			}
		})
	}
}
