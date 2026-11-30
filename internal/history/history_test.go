package history

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"quiz/internal/game"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

var (
	t0     = time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	alice  = "0123456789abcdef0123456789abcdef" // un identifiant d'animateur valide (32 hexa)
	bob    = "fedcba9876543210fedcba9876543210"
	quizQs = []game.Question{{Text: "Q ?", Choices: []string{"a", "b"}, Answer: 1}}
)

func newStore(t *testing.T, dir string) (*Store, *fakeClock) {
	t.Helper()
	clock := &fakeClock{now: t0}
	s, err := New(dir, clock)
	if err != nil {
		t.Fatal(err)
	}
	return s, clock
}

// H1 : un quiz enregistré se relit à l'identique, même après un redémarrage (nouveau Store
// sur le même dossier) ; les plus récents d'abord ; chaque animateur ne voit que les siens.
func TestQuizzes_H1(t *testing.T) {
	dir := t.TempDir()
	s, clock := newStore(t, dir)
	q1, err := s.SaveQuiz(alice, "Cours de Go", quizQs)
	if err != nil {
		t.Fatal(err)
	}
	clock.now = t0.Add(time.Hour)
	q2, _ := s.SaveQuiz(alice, "Cours de C", quizQs)
	if q1.ID != "1" || q2.ID != "2" {
		t.Errorf("ids = %q, %q ; want 1, 2", q1.ID, q2.ID)
	}

	restarted, _ := newStore(t, dir)
	got, err := restarted.Quizzes(alice)
	if err != nil {
		t.Fatal(err)
	}
	want := []Quiz{
		{ID: "2", Title: "Cours de C", Created: t0.Add(time.Hour), Questions: quizQs},
		{ID: "1", Title: "Cours de Go", Created: t0, Questions: quizQs},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Quizzes =\n%+v\nwant\n%+v", got, want)
	}
	if other, _ := restarted.Quizzes(bob); len(other) != 0 {
		t.Errorf("Bob voit %d quiz d'Alice", len(other))
	}
	if _, err := restarted.Quiz(alice, "99"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Quiz(99) err = %v, want %v", err, ErrNotFound)
	}
	if _, err := restarted.Quiz(bob, "1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Bob lit le quiz d'Alice : err = %v, want %v", err, ErrNotFound)
	}
}

// H2 : un quiz corrigé est mis à jour, seulement si les nouvelles questions sont valides (R16).
func TestUpdateQuiz_H2(t *testing.T) {
	s, _ := newStore(t, t.TempDir())
	q, _ := s.SaveQuiz(alice, "Cours", quizQs)
	fixed := []game.Question{{Text: "Corrigée ?", Choices: []string{"x", "y", "z"}, Answer: 2}}
	if err := s.UpdateQuiz(alice, q.ID, fixed); err != nil {
		t.Fatalf("UpdateQuiz err = %v", err)
	}
	bad := []game.Question{{Text: "Q", Choices: []string{"seul"}}}
	if err := s.UpdateQuiz(alice, q.ID, bad); !errors.Is(err, game.ErrInvalidQuiz) {
		t.Errorf("questions invalides : err = %v, want %v", err, game.ErrInvalidQuiz)
	}
	if err := s.UpdateQuiz(alice, "99", fixed); !errors.Is(err, ErrNotFound) {
		t.Errorf("id inconnu : err = %v, want %v", err, ErrNotFound)
	}
	got, _ := s.Quiz(alice, q.ID)
	if !reflect.DeepEqual(got.Questions, fixed) {
		t.Errorf("questions = %+v, want %+v", got.Questions, fixed)
	}
}

// H1 : une partie terminée est enregistrée avec sa date, son classement et son détail (H3).
func TestGames_H1(t *testing.T) {
	dir := t.TempDir()
	s, _ := newStore(t, dir)
	rec := GameRecord{
		Code: "AB3X9K", QuizTitle: "Cours de Go",
		Leaderboard: []game.Entry{{Rank: 1, Pseudo: "Raph", Score: 1000}, {Rank: 2, Pseudo: "Léa", Score: 0}},
		Report: []game.QuestionReport{{Text: "Q ?", Choices: []string{"a", "b"}, Answer: 1,
			Responses: []game.Response{{Pseudo: "Raph", Choice: 1}, {Pseudo: "Léa", Choice: -1}}}},
	}
	saved, err := s.SaveGame(alice, rec)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID != "1" || !saved.Finished.Equal(t0) {
		t.Errorf("ID = %q, Finished = %v ; want 1, %v", saved.ID, saved.Finished, t0)
	}
	restarted, _ := newStore(t, dir)
	got, err := restarted.Game(alice, "1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, saved) {
		t.Errorf("Game =\n%+v\nwant\n%+v", got, saved)
	}
	if list, _ := restarted.Games(alice); len(list) != 1 {
		t.Errorf("Games() : %d partie(s), want 1", len(list))
	}
	if _, err := restarted.Game(bob, "1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Bob lit la partie d'Alice : err = %v", err)
	}
}

// Sécurité : l'identifiant d'animateur devient un nom de fichier. Tout ce qui n'est pas
// exactement 32 caractères hexadécimaux minuscules est refusé, et rien n'est écrit.
func TestBadOwner(t *testing.T) {
	dir := t.TempDir()
	s, _ := newStore(t, dir)
	for _, owner := range []string{"", "../../etc/passwd", "../" + alice[3:], "0123456789ABCDEF0123456789ABCDEF", alice + "0", alice[:31]} {
		if _, err := s.SaveQuiz(owner, "x", quizQs); !errors.Is(err, ErrBadOwner) {
			t.Errorf("SaveQuiz(%q) err = %v, want %v", owner, err, ErrBadOwner)
		}
		if _, err := s.Quizzes(owner); !errors.Is(err, ErrBadOwner) {
			t.Errorf("Quizzes(%q) err = %v, want %v", owner, err, ErrBadOwner)
		}
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Errorf("%d fichier(s) créé(s), want 0", len(entries))
	}
}

// Perte de données : un fichier abîmé n'est JAMAIS écrasé ; l'erreur remonte.
func TestCorruptedFile(t *testing.T) {
	dir := t.TempDir()
	s, _ := newStore(t, dir)
	path := filepath.Join(dir, alice+".json")
	garbage := []byte("{pas du json")
	if err := os.WriteFile(path, garbage, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveQuiz(alice, "x", quizQs); err == nil {
		t.Error("SaveQuiz sur un fichier abîmé : err = nil")
	}
	if got, _ := os.ReadFile(path); string(got) != string(garbage) {
		t.Errorf("fichier abîmé écrasé : %q", got)
	}
}

// Concurrence : 20 parties enregistrées en même temps, aucune perdue (lancé avec -race).
func TestConcurrentSaves(t *testing.T) {
	s, _ := newStore(t, t.TempDir())
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := s.SaveGame(alice, GameRecord{Code: fmt.Sprintf("C%d", i)}); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if list, _ := s.Games(alice); len(list) != 20 {
		t.Errorf("Games() : %d, want 20", len(list))
	}
}
