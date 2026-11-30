package game

import (
	"slices"
	"testing"
)

// Sécurité : la bonne réponse n'est révélée que lorsque la question est fermée.
// Rappel twoQuestions : bonne réponse n°0 = 1, n°1 = 0.
func TestRevealedAnswer(t *testing.T) {
	tests := []struct {
		name   string
		setup  []string
		want   int
		wantOK bool
	}{
		{"Lobby", nil, 0, false},
		{"question n°0 ouverte : cachée", []string{"start"}, 0, false},
		{"question n°0 fermée : révélée", []string{"start", "next"}, 1, true},
		{"question n°1 ouverte : cachée", []string{"start", "next", "next"}, 0, false},
		{"question n°1 fermée : révélée", []string{"start", "next", "next", "next"}, 0, true},
		{"partie terminée", []string{"start", "next", "next", "next", "next"}, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newPlayingGame(t, tc.setup, "Raph")
			got, ok := g.RevealedAnswer()
			if ok != tc.wantOK || (ok && got != tc.want) {
				t.Errorf("RevealedAnswer() = (%d, %v), want (%d, %v)", got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

// La question en cours (texte + choix) n'est visible qu'en Question ou QuestionClosed.
func TestCurrentQuestionText(t *testing.T) {
	g, _ := newPlayingGame(t, nil, "Raph")
	if _, _, ok := g.QuestionText(); ok {
		t.Error("QuestionText en Lobby : ok = true, want false")
	}
	_ = g.Start(testHost)
	text, choices, ok := g.QuestionText()
	if !ok || text != "2 + 2 ?" || !slices.Equal(choices, []string{"3", "4"}) {
		t.Errorf("QuestionText = (%q, %q, %v), want (\"2 + 2 ?\", [3 4], true)", text, choices, ok)
	}
	choices[0] = "Pirate" // une copie : la partie ne doit pas changer
	if _, c, _ := g.QuestionText(); c[0] != "3" {
		t.Errorf("choix modifié de l'extérieur : %q", c)
	}
	if got := g.QuestionCount(); got != 2 {
		t.Errorf("QuestionCount() = %d, want 2", got)
	}
}

// PseudoOf retrouve le pseudo d'un joueur à partir de son token.
func TestPseudoOf(t *testing.T) {
	g, tok := newPlayingGame(t, nil, "Raph", "Léa")
	tests := []struct {
		token, want string
		wantOK      bool
	}{
		{tok["Léa"], "Léa", true},
		{"pirate", "", false},
		{"", "", false},
		{testHost, "", false},
	}
	for _, tc := range tests {
		if got, ok := g.PseudoOf(tc.token); got != tc.want || ok != tc.wantOK {
			t.Errorf("PseudoOf(%q) = (%q, %v), want (%q, %v)", tc.token, got, ok, tc.want, tc.wantOK)
		}
	}
}
