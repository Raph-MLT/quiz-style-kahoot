package game

import (
	"crypto/rand"
	"errors"
	"testing"
	"time"
)

// fakeClock : une horloge que le test avance à la main (jamais de time.Sleep).
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// timedGame : partie twoQuestions, chrono de 20 s, joueurs Raph et Léa, démarrée à t=0.
func timedGame(t *testing.T) (*Game, *fakeClock, map[string]string) {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	g := NewGame("AB3X9K", testHost, twoQuestions, WithTimer(clock, 20*time.Second))
	tok := map[string]string{}
	for _, p := range []string{"Raph", "Léa"} {
		tok[p], _ = g.Join(p, rand.Reader)
	}
	if err := g.Start(testHost); err != nil {
		t.Fatal(err)
	}
	return g, clock, tok
}

// B1 : points = 500 + 500 × restant / durée (arrondi en dessous), seulement si c'est juste.
// Calculs à la main (durée 20 s, bonne réponse n°0 = choix 1) :
//
//	t=0     : 500 + 500×20/20       = 1000
//	t=10 s  : 500 + 500×10/20       = 750
//	t=15 s  : 500 + 500×5/20        = 625
//	t=19 s  : 500 + 500×1/20        = 525
//	t=20 s - 1 ns : 500 + 0,000000025 → 500
func TestTimer_B1_Points(t *testing.T) {
	tests := []struct {
		name    string
		elapsed time.Duration
		choice  int
		want    int
	}{
		{"t=0, bonne réponse", 0, 1, 1000},
		{"t=10 s", 10 * time.Second, 1, 750},
		{"t=15 s", 15 * time.Second, 1, 625},
		{"t=19 s", 19 * time.Second, 1, 525},
		{"juste avant la fin", 20*time.Second - time.Nanosecond, 1, 500},
		{"mauvaise réponse à t=0 : 0", 0, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, clock, tok := timedGame(t)
			clock.Advance(tc.elapsed)
			if err := g.Answer(tok["Raph"], 0, tc.choice); err != nil {
				t.Fatalf("Answer err = %v", err)
			}
			_ = g.Next(testHost) // ferme : les points deviennent visibles (R21)
			if got := g.Scores()["Raph"]; got != tc.want {
				t.Errorf("score = %d, want %d", got, tc.want)
			}
		})
	}
}

// B1 : une réponse pile à la fin, ou après, est refusée (ErrTimeUp) ; la question se ferme.
func TestTimer_B1_TimeUp(t *testing.T) {
	for _, elapsed := range []time.Duration{20 * time.Second, 25 * time.Second} {
		g, clock, tok := timedGame(t)
		clock.Advance(elapsed)
		if err := g.Answer(tok["Raph"], 0, 1); !errors.Is(err, ErrTimeUp) {
			t.Errorf("t=%v : err = %v, want %v", elapsed, err, ErrTimeUp)
		}
		if g.State() != QuestionClosed || g.AnswerCount() != 0 {
			t.Errorf("t=%v : état %v, %d réponse(s) ; want QuestionClosed, 0", elapsed, g.State(), g.AnswerCount())
		}
		if got := g.Scores()["Raph"]; got != 0 {
			t.Errorf("t=%v : score = %d, want 0", elapsed, got)
		}
	}
}

// B1 : le serveur ferme la question quand le temps est écoulé (Tick), même sans réponse.
func TestTimer_B1_Tick(t *testing.T) {
	g, clock, _ := timedGame(t)
	clock.Advance(19 * time.Second)
	g.Tick()
	if g.State() != QuestionOpen {
		t.Errorf("t=19 s : State() = %v, want Question", g.State())
	}
	before := g.Version()
	clock.Advance(time.Second) // t=20 s
	g.Tick()
	if g.State() != QuestionClosed {
		t.Errorf("t=20 s : State() = %v, want QuestionClosed", g.State())
	}
	if g.Version() <= before {
		t.Error("fermeture par le chrono : version inchangée (les pages ne se rechargeraient pas)")
	}
}

// B1 : le chrono repart à chaque question. n°1 ouverte à t=30 s, réponse à t=35 s :
// 500 + 500×15/20 = 875.
func TestTimer_B1_RestartsEachQuestion(t *testing.T) {
	g, clock, tok := timedGame(t)
	_ = g.Next(testHost) // ferme n°0 à t=0
	clock.Advance(30 * time.Second)
	_ = g.Next(testHost) // ouvre n°1 à t=30 s
	clock.Advance(5 * time.Second)
	if err := g.Answer(tok["Raph"], 1, 0); err != nil {
		t.Fatalf("Answer err = %v", err)
	}
	_ = g.Next(testHost)
	if got := g.Scores()["Raph"]; got != 875 {
		t.Errorf("score = %d, want 875", got)
	}
	if left, ok := g.TimeLeft(); ok {
		t.Errorf("TimeLeft() sur question fermée = (%v, true), want (_, false)", left)
	}
}

// B1 : TimeLeft pour l'affichage ; sans chrono, il n'y en a pas.
func TestTimer_B1_TimeLeft(t *testing.T) {
	g, clock, _ := timedGame(t)
	clock.Advance(5 * time.Second)
	if left, ok := g.TimeLeft(); !ok || left != 15*time.Second {
		t.Errorf("TimeLeft() = (%v, %v), want (15s, true)", left, ok)
	}
	plain, _ := newPlayingGame(t, []string{"start"}, "Raph")
	if _, ok := plain.TimeLeft(); ok {
		t.Error("partie sans chrono : TimeLeft ok = true")
	}
	plain.Tick() // sans chrono : ne fait rien
	if plain.State() != QuestionOpen {
		t.Errorf("Tick sans chrono : State() = %v, want Question", plain.State())
	}
}
