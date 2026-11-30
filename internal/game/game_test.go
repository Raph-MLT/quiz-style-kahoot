package game

import "testing"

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
