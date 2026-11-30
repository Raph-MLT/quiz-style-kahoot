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

// R19 : une seule réponse par joueur et par question ; la première compte.
// Une deuxième renvoie ErrAlreadyAnswered et ne change pas la réponse enregistrée.
func TestAnswer_R19_OnlyOnce(t *testing.T) {
	t.Run("2e réponse différente : refusée, la 1re reste", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
		if err := g.Answer(tok["Raph"], 0, 0); err != nil {
			t.Fatalf("1re réponse : erreur inattendue %v", err)
		}
		if err := g.Answer(tok["Raph"], 0, 1); !errors.Is(err, ErrAlreadyAnswered) {
			t.Errorf("2e réponse err = %v, want %v", err, ErrAlreadyAnswered)
		}
		if c, ok := g.AnswerOf(tok["Raph"]); !ok || c != 0 {
			t.Errorf("AnswerOf = (%d, %v), want (0, true)", c, ok)
		}
		if got := g.AnswerCount(); got != 1 {
			t.Errorf("AnswerCount() = %d, want 1", got)
		}
	})
	t.Run("2e réponse identique : refusée aussi", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
		_ = g.Answer(tok["Raph"], 0, 1)
		if err := g.Answer(tok["Raph"], 0, 1); !errors.Is(err, ErrAlreadyAnswered) {
			t.Errorf("2e réponse err = %v, want %v", err, ErrAlreadyAnswered)
		}
	})
	t.Run("réponse refusée puis valide : la valide compte", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
		_ = g.Answer(tok["Raph"], 0, 9) // ErrInvalidChoice : ne compte pas
		if err := g.Answer(tok["Raph"], 0, 1); err != nil {
			t.Errorf("réponse valide err = %v, want nil", err)
		}
		if c, ok := g.AnswerOf(tok["Raph"]); !ok || c != 1 {
			t.Errorf("AnswerOf = (%d, %v), want (1, true)", c, ok)
		}
	})
	t.Run("une réponse par question, pas par partie", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
		_ = g.Answer(tok["Raph"], 0, 0)
		if err := g.Next(testHost); err != nil { // ferme n°0
			t.Fatal(err)
		}
		if err := g.Next(testHost); err != nil { // ouvre n°1
			t.Fatal(err)
		}
		if c, ok := g.AnswerOf(tok["Raph"]); ok {
			t.Errorf("AnswerOf sur n°1 avant de répondre = (%d, true), want (_, false)", c)
		}
		if err := g.Answer(tok["Raph"], 1, 2); err != nil {
			t.Errorf("réponse à la n°1 err = %v, want nil", err)
		}
		if c, ok := g.AnswerOf(tok["Raph"]); !ok || c != 2 {
			t.Errorf("AnswerOf = (%d, %v), want (2, true)", c, ok)
		}
	})
	t.Run("AnswerOf d'un joueur inconnu : rien", func(t *testing.T) {
		g, _ := newPlayingGame(t, []string{"start"}, "Raph")
		if c, ok := g.AnswerOf("pirate"); ok {
			t.Errorf("AnswerOf(pirate) = (%d, true), want (_, false)", c)
		}
	})
}

// R20 : la question se ferme quand l'hôte la ferme, ou dès que TOUS les joueurs ont répondu.
func TestAnswer_R20_AutoClose(t *testing.T) {
	t.Run("1 réponse sur 2 : reste ouverte", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
		_ = g.Answer(tok["Raph"], 0, 1)
		if got := g.State(); got != QuestionOpen {
			t.Errorf("State() = %v, want %v", got, QuestionOpen)
		}
	})
	t.Run("2 réponses sur 2 : fermée, même question", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
		_ = g.Answer(tok["Raph"], 0, 1)
		if err := g.Answer(tok["Léa"], 0, 0); err != nil {
			t.Fatalf("Answer(Léa) err = %v", err)
		}
		if got := g.State(); got != QuestionClosed {
			t.Errorf("State() = %v, want %v", got, QuestionClosed)
		}
		if got := g.CurrentQuestion(); got != 0 {
			t.Errorf("CurrentQuestion() = %d, want 0", got)
		}
	})
	t.Run("1 seul joueur qui répond : fermée", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph")
		_ = g.Answer(tok["Raph"], 0, 0)
		if got := g.State(); got != QuestionClosed {
			t.Errorf("State() = %v, want %v", got, QuestionClosed)
		}
	})
	t.Run("réponse refusée du dernier joueur : reste ouverte", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
		_ = g.Answer(tok["Raph"], 0, 1)
		_ = g.Answer(tok["Léa"], 0, 7) // ErrInvalidChoice
		if got := g.State(); got != QuestionOpen {
			t.Errorf("State() = %v, want %v", got, QuestionOpen)
		}
	})
	t.Run("après fermeture auto, Next ouvre la question suivante", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph")
		_ = g.Answer(tok["Raph"], 0, 1)
		if err := g.Next(testHost); err != nil {
			t.Fatalf("Next err = %v, want nil", err)
		}
		if g.State() != QuestionOpen || g.CurrentQuestion() != 1 {
			t.Errorf("après Next : %v n°%d, want Question n°1", g.State(), g.CurrentQuestion())
		}
		if got := g.AnswerCount(); got != 0 {
			t.Errorf("AnswerCount() sur n°1 = %d, want 0", got)
		}
	})
	t.Run("fermeture auto de la dernière, puis Next : Finished", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start", "next", "next"}, "Raph")
		_ = g.Answer(tok["Raph"], 1, 0)
		if err := g.Next(testHost); err != nil {
			t.Fatalf("Next err = %v", err)
		}
		if got := g.State(); got != Finished {
			t.Errorf("State() = %v, want %v", got, Finished)
		}
	})
	t.Run("l'hôte ferme avant que tous aient répondu", func(t *testing.T) {
		g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
		_ = g.Answer(tok["Raph"], 0, 1)
		if err := g.Next(testHost); err != nil {
			t.Fatalf("Next err = %v", err)
		}
		if got := g.State(); got != QuestionClosed {
			t.Errorf("State() = %v, want %v", got, QuestionClosed)
		}
		if err := g.Answer(tok["Léa"], 0, 1); !errors.Is(err, ErrNoOpenQuestion) {
			t.Errorf("réponse après fermeture err = %v, want %v", err, ErrNoOpenQuestion)
		}
	})
}
