package game

import "testing"

// R21 : bonne réponse = 1000 points, mauvaise = 0. Jamais négatif.
func TestPoints_R21(t *testing.T) {
	if got, want := Points(true), 1000; got != want {
		t.Errorf("Points(true) = %d, want %d", got, want)
	}
	if got, want := Points(false), 0; got != want {
		t.Errorf("Points(false) = %d, want %d", got, want)
	}
}

// R21 : scores de la partie. Rappel twoQuestions : bonne réponse n°0 = choix 1, n°1 = choix 0.
// "answers" : pour chaque question jouée, le choix de Raph (-1 = pas de réponse). Léa ne répond
// jamais, donc la question reste ouverte jusqu'au Next de l'hôte.
func TestScores_R21(t *testing.T) {
	tests := []struct {
		name    string
		answers []int
		want    int
	}{
		{"bonne réponse à la n°0", []int{1}, 1000},
		{"mauvaise réponse à la n°0", []int{0}, 0},
		{"pas de réponse", []int{-1}, 0},
		{"deux bonnes réponses", []int{1, 0}, 2000},
		{"une bonne, une mauvaise", []int{1, 2}, 1000},
		{"deux mauvaises : 0, jamais négatif", []int{0, 1}, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
			for q, c := range tc.answers {
				if q > 0 {
					_ = g.Next(testHost) // ouvre la question q
				}
				if c >= 0 {
					if err := g.Answer(tok["Raph"], q, c); err != nil {
						t.Fatalf("Answer(n°%d, %d) err = %v", q, c, err)
					}
				}
				_ = g.Next(testHost) // ferme la question q
			}
			scores := g.Scores()
			if got := scores["Raph"]; got != tc.want {
				t.Errorf("score de Raph = %d, want %d", got, tc.want)
			}
			if got, ok := scores["Léa"]; !ok || got != 0 {
				t.Errorf("score de Léa = (%d, %v), want (0, true)", got, ok)
			}
		})
	}
}

// R21 + R19 : une 2e réponse ne change pas le score.
func TestScores_R21_SecondAnswerIgnored(t *testing.T) {
	tests := []struct {
		name          string
		first, second int
		want          int
	}{
		{"bonne puis mauvaise : 1000", 1, 0, 1000},
		{"mauvaise puis bonne : 0", 0, 1, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
			_ = g.Answer(tok["Raph"], 0, tc.first)
			_ = g.Answer(tok["Raph"], 0, tc.second) // ErrAlreadyAnswered
			_ = g.Next(testHost)
			if got := g.Scores()["Raph"]; got != tc.want {
				t.Errorf("score = %d, want %d", got, tc.want)
			}
		})
	}
}

// R21 (sécurité) : pendant que la question est ouverte, le score ne bouge pas encore :
// sinon un joueur devinerait la bonne réponse en regardant son score.
func TestScores_R21_HiddenWhileOpen(t *testing.T) {
	g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
	_ = g.Answer(tok["Raph"], 0, 1) // bonne réponse
	if got := g.Scores()["Raph"]; got != 0 {
		t.Errorf("score pendant la question = %d, want 0", got)
	}
	_ = g.Next(testHost) // fermeture
	if got := g.Scores()["Raph"]; got != 1000 {
		t.Errorf("score après fermeture = %d, want 1000", got)
	}
}
