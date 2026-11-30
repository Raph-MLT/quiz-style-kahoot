package game

import (
	"crypto/rand"
	"errors"
	"reflect"
	"testing"
)

// B2 : Version augmente à chaque changement visible, et seulement dans ce cas
// (les navigateurs rechargent la page quand elle change).
func TestVersion_B2(t *testing.T) {
	g := NewGame("AB3X9K", testHost, twoQuestions)
	steps := []struct {
		name    string
		do      func() error
		changes bool
	}{
		{"Join Raph", func() error { _, err := g.Join("Raph", rand.Reader); return err }, true},
		{"Join refusé (pseudo pris)", func() error { _, err := g.Join("raph", rand.Reader); return err }, false},
		{"Join Léa", func() error { _, err := g.Join("Léa", rand.Reader); return err }, true},
		{"Start refusé (pas l'hôte)", func() error { return g.Start("pirate") }, false},
		{"Start", func() error { return g.Start(testHost) }, true},
		{"réponse refusée (joueur inconnu)", func() error { return g.Answer("pirate", 0, 0) }, false},
		{"Next (fermeture)", func() error { return g.Next(testHost) }, true},
		{"Next (question suivante)", func() error { return g.Next(testHost) }, true},
	}
	for _, s := range steps {
		before := g.Version()
		_ = s.do()
		after := g.Version()
		if s.changes && after <= before {
			t.Errorf("%s : version %d → %d, want une augmentation", s.name, before, after)
		}
		if !s.changes && after != before {
			t.Errorf("%s : version %d → %d, want inchangée", s.name, before, after)
		}
	}
}

// B2 : une réponse acceptée change la version (le compteur de réponses de l'hôte bouge).
func TestVersion_B2_Answer(t *testing.T) {
	g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
	before := g.Version()
	if err := g.Answer(tok["Raph"], 0, 1); err != nil {
		t.Fatal(err)
	}
	if g.Version() <= before {
		t.Errorf("version inchangée après une réponse acceptée")
	}
}

// H3 : à la fin de la partie, le détail de chaque question : qui a répondu quoi
// (-1 = pas de réponse), dans l'ordre d'arrivée des joueurs. Avant la fin : rien
// (sinon on révélerait les bonnes réponses).
func TestReport_H3(t *testing.T) {
	g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa", "Zoé")
	_ = g.Answer(tok["Raph"], 0, 1) // bonne réponse (n°0 : 1)
	_ = g.Answer(tok["Léa"], 0, 0)  // mauvaise ; Zoé ne répond pas
	if r := g.Report(); r != nil {
		t.Errorf("Report() pendant la partie = %v, want nil", r)
	}
	_ = g.Next(testHost)           // ferme n°0
	_ = g.Next(testHost)           // ouvre n°1
	_ = g.Answer(tok["Zoé"], 1, 0) // bonne (n°1 : 0)
	_ = g.Next(testHost)           // ferme n°1
	_ = g.Next(testHost)           // Finished
	want := []QuestionReport{
		{Text: "2 + 2 ?", Choices: []string{"3", "4"}, Answer: 1,
			Responses: []Response{{"Raph", 1}, {"Léa", 0}, {"Zoé", -1}}},
		{Text: "Capitale de la France ?", Choices: []string{"Paris", "Lyon", "Nice"}, Answer: 0,
			Responses: []Response{{"Raph", -1}, {"Léa", -1}, {"Zoé", 0}}},
	}
	if got := g.Report(); !reflect.DeepEqual(got, want) {
		t.Errorf("Report() =\n%+v\nwant\n%+v", got, want)
	}
}

// H2 : en salle d'attente, l'hôte peut remplacer les questions (relecture d'un quiz généré).
func TestSetQuestions_H2(t *testing.T) {
	fixed := []Question{{Text: "Corrigée ?", Choices: []string{"x", "y"}, Answer: 0}}
	tests := []struct {
		name      string
		setup     []string
		token     string
		questions []Question
		wantErr   error
		wantCount int
	}{
		{"hôte en Lobby : remplacé", nil, testHost, fixed, nil, 1},
		{"pas l'hôte", nil, "pirate", fixed, ErrNotHost, 2},
		{"partie démarrée", []string{"start"}, testHost, fixed, ErrInvalidTransition, 2},
		{"questions invalides (R16)", nil, testHost, []Question{{Text: "Q", Choices: []string{"seul"}}}, ErrInvalidQuiz, 2},
		{"aucune question (R16)", nil, testHost, nil, ErrInvalidQuiz, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newPlayingGame(t, tc.setup, "Raph")
			err := g.SetQuestions(tc.token, tc.questions)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
			if got := g.QuestionCount(); got != tc.wantCount {
				t.Errorf("QuestionCount() = %d, want %d", got, tc.wantCount)
			}
		})
	}
	t.Run("les nouvelles questions sont jouées", func(t *testing.T) {
		g, _ := newPlayingGame(t, nil, "Raph")
		_ = g.SetQuestions(testHost, fixed)
		_ = g.Start(testHost)
		if text, _, _ := g.QuestionText(); text != "Corrigée ?" {
			t.Errorf("QuestionText() = %q, want %q", text, "Corrigée ?")
		}
	})
}

// B2 : StageVersion ne change qu'aux étapes (arrivée, démarrage, question suivante,
// fermeture) : la réponse d'un camarade ne recharge pas la page des autres joueurs.
func TestStageVersion_B2(t *testing.T) {
	g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa")
	before := g.StageVersion()
	_ = g.Answer(tok["Raph"], 0, 1) // 1 réponse sur 2 : la question reste ouverte
	if g.StageVersion() != before {
		t.Errorf("réponse d'un joueur : StageVersion %d → %d, want inchangée", before, g.StageVersion())
	}
	_ = g.Answer(tok["Léa"], 0, 0) // 2 sur 2 : fermeture automatique = nouvelle étape
	if g.StageVersion() <= before {
		t.Error("fermeture automatique : StageVersion inchangée")
	}
	mid := g.StageVersion()
	_ = g.Next(testHost)
	if g.StageVersion() <= mid {
		t.Error("question suivante : StageVersion inchangée")
	}
	lobby := NewGame("AB3X9K", testHost, twoQuestions)
	v := lobby.StageVersion()
	_, _ = lobby.Join("Zoé", rand.Reader)
	if lobby.StageVersion() <= v {
		t.Error("arrivée d'un joueur : StageVersion inchangée")
	}
}

// H2 : les questions complètes (avec les bonnes réponses) ne sont données qu'à l'hôte,
// et seulement en salle d'attente (pour la relecture) ; c'est une copie.
func TestQuestions_H2(t *testing.T) {
	g, tok := newPlayingGame(t, nil, "Raph")
	if _, err := g.Questions(tok["Raph"]); !errors.Is(err, ErrNotHost) {
		t.Errorf("joueur : err = %v, want %v", err, ErrNotHost)
	}
	qs, err := g.Questions(testHost)
	if err != nil || !reflect.DeepEqual(qs, twoQuestions) {
		t.Fatalf("hôte : (%+v, %v), want (twoQuestions, nil)", qs, err)
	}
	qs[0].Choices[0] = "Pirate"
	if again, _ := g.Questions(testHost); again[0].Choices[0] != "3" {
		t.Error("la copie renvoyée partage les choix avec la partie")
	}
	_ = g.Start(testHost)
	if _, err := g.Questions(testHost); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("après Start : err = %v, want %v", err, ErrInvalidTransition)
	}
}
