package game

import "testing"

// Test bidon de l'étape 0 : vérifie seulement que `go test` trouve et lance nos tests.
// Il sera supprimé dès que le premier vrai test (R1) existera.
func TestSetup(t *testing.T) {
	got := 1 + 1
	want := 2
	if got != want {
		t.Errorf("1 + 1 = %d, want %d", got, want)
	}
}
