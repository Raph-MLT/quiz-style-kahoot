package game

import (
	"crypto/rand"
	"slices"
	"testing"
)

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
