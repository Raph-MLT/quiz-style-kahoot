package store

import (
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"quiz/internal/game"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// B1 : les options (chrono) sont appliquées aux parties créées, et chaque accès via With
// fait avancer le chrono : une question dont le temps est écoulé est fermée.
func TestWith_B1_TimerTicks(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	s := New(rand.Reader, game.WithTimer(clock, 20*time.Second))
	code, host, _ := s.Create(questions)
	_, _, _ = s.Join(code, "Raph")
	_ = s.With(code, func(g *game.Game) error { return g.Start(host) })
	clock.Advance(20 * time.Second)
	var st game.State
	_ = s.With(code, func(g *game.Game) error { st = g.State(); return nil })
	if st != game.QuestionClosed {
		t.Errorf("State() après 20 s = %v, want QuestionClosed", st)
	}
}

// Nettoyage : Prune supprime les parties sans activité depuis plus de maxIdle,
// et garde les autres. Un accès via With compte comme une activité.
func TestPrune(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	s := New(rand.Reader)
	s.UseClock(clock)
	old, _, _ := s.Create(questions)    // créée à 9 h, plus jamais touchée
	active, _, _ := s.Create(questions) // créée à 9 h, utilisée à 14 h
	clock.Advance(5 * time.Hour)
	_ = s.With(active, func(*game.Game) error { return nil })
	clock.Advance(2 * time.Hour) // 16 h : la limite (6 h d'inactivité) est 10 h

	if got := s.Prune(6 * time.Hour); got != 1 {
		t.Errorf("Prune() = %d, want 1", got)
	}
	if got := s.Count(); got != 1 {
		t.Errorf("Count() = %d, want 1", got)
	}
	if err := s.With(old, func(*game.Game) error { return nil }); !errors.Is(err, ErrGameNotFound) {
		t.Errorf("partie inactive : err = %v, want %v", err, ErrGameNotFound)
	}
	if err := s.With(active, func(*game.Game) error { return nil }); err != nil {
		t.Errorf("partie active : err = %v, want nil", err)
	}
}
