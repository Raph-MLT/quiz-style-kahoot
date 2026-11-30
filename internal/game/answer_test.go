package game

import (
	"crypto/rand"
	"errors"
	"testing"
)

// newPlayingGame crée une partie avec twoQuestions et les joueurs donnés, joue "setup"
// avec le token hôte, et renvoie la partie et le token de chaque joueur.
// Rappel twoQuestions : n°0 = 2 choix (bonne réponse 1), n°1 = 3 choix (bonne réponse 0).
func newPlayingGame(t *testing.T, setup []string, pseudos ...string) (*Game, map[string]string) {
	t.Helper()
	g := NewGame("AB3X9K", testHost, twoQuestions)
	tokens := map[string]string{}
	for _, p := range pseudos {
		tok, err := g.Join(p, rand.Reader)
		if err != nil {
			t.Fatalf("Join(%q) : erreur inattendue %v", p, err)
		}
		tokens[p] = tok
	}
	for i, a := range setup {
		if err := act(g, a, testHost); err != nil {
			t.Fatalf("setup[%d] %s : erreur inattendue %v", i, a, err)
		}
	}
	return g, tokens
}

// R17 + R18 : un joueur envoie (token, n° de question, n° de choix).
// Refus si : joueur inconnu, aucune question ouverte, mauvais n° de question, choix hors limites.
// Un refus ne compte pas comme une réponse (AnswerCount inchangé).
// La partie a 2 joueurs (Raph, Léa) : une seule réponse ne ferme donc pas la question.
func TestAnswer_R17_R18(t *testing.T) {
	tests := []struct {
		name      string
		setup     []string
		token     string // "<Raph>" = vrai token de Raph
		question  int
		choice    int
		wantErr   error
		wantCount int
	}{
		{"R17 : réponse valide, choix 0", []string{"start"}, "<Raph>", 0, 0, nil, 1},
		{"R17 : réponse valide, dernier choix (1 sur 2)", []string{"start"}, "<Raph>", 0, 1, nil, 1},
		{"R17 : question n°1, dernier choix (2 sur 3)", []string{"start", "next", "next"}, "<Raph>", 1, 2, nil, 1},
		{"R18 : joueur inconnu", []string{"start"}, "pirate", 0, 0, ErrUnknownPlayer, 0},
		{"R18 : token vide", []string{"start"}, "", 0, 0, ErrUnknownPlayer, 0},
		{"R18 : token hôte (pas un joueur)", []string{"start"}, testHost, 0, 0, ErrUnknownPlayer, 0},
		{"R18 : en Lobby", nil, "<Raph>", 0, 0, ErrNoOpenQuestion, 0},
		{"R18 : question fermée", []string{"start", "next"}, "<Raph>", 0, 0, ErrNoOpenQuestion, 0},
		{"R18 : partie terminée", []string{"start", "next", "next", "next", "next"}, "<Raph>", 1, 0, ErrNoOpenQuestion, 0},
		{"R18 : question future", []string{"start"}, "<Raph>", 1, 0, ErrWrongQuestion, 0},
		{"R18 : réponse en retard", []string{"start", "next", "next"}, "<Raph>", 0, 0, ErrWrongQuestion, 0},
		{"R18 : n° de question négatif", []string{"start"}, "<Raph>", -1, 0, ErrWrongQuestion, 0},
		{"R18 : choix négatif", []string{"start"}, "<Raph>", 0, -1, ErrInvalidChoice, 0},
		{"R18 : choix = nombre de choix (2)", []string{"start"}, "<Raph>", 0, 2, ErrInvalidChoice, 0},
		{"R18 : choix 3 sur une question à 3 choix", []string{"start", "next", "next"}, "<Raph>", 1, 3, ErrInvalidChoice, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, tokens := newPlayingGame(t, tc.setup, "Raph", "Léa")
			tok := tc.token
			if tok == "<Raph>" {
				tok = tokens["Raph"]
			}
			err := g.Answer(tok, tc.question, tc.choice)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Answer err = %v, want %v", err, tc.wantErr)
			}
			if got := g.AnswerCount(); got != tc.wantCount {
				t.Errorf("AnswerCount() = %d, want %d", got, tc.wantCount)
			}
		})
	}
}
