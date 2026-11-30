// Package history garde les quiz et les parties terminées de chaque animateur,
// dans un fichier JSON par animateur (dossier data/ par défaut).
package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"

	"quiz/internal/game"
)

var (
	ErrNotFound = errors.New("introuvable dans ton historique")
	ErrBadOwner = errors.New("identifiant d'animateur invalide")
)

// ownerRe : l'identifiant devient un nom de fichier, donc seulement 32 hexadécimaux
// (jamais de « / » ni de « .. »).
var ownerRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Quiz : un quiz réutilisable (H1).
type Quiz struct {
	ID        string
	Title     string
	Created   time.Time
	Questions []game.Question
}

// GameRecord : une partie terminée (H1), avec le détail par question (H3).
type GameRecord struct {
	ID          string
	Code        string
	QuizTitle   string
	Finished    time.Time
	Leaderboard []game.Entry
	Report      []game.QuestionReport
}

// data : le contenu du fichier d'un animateur.
type data struct {
	Quizzes []Quiz
	Games   []GameRecord
}

// Store lit et écrit les fichiers ; un seul verrou pour tous (peu d'écritures).
type Store struct {
	mu    sync.Mutex
	dir   string
	clock game.Clock
}

// New prépare le dossier dir.
func New(dir string, clock game.Clock) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{dir: dir, clock: clock}, nil
}

// update lit le fichier de owner, applique fn, puis réécrit le fichier de façon
// atomique (fichier temporaire + rename : jamais de fichier à moitié écrit).
func (s *Store) update(owner string, fn func(*data) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.load(owner)
	if err != nil {
		return err // fichier abîmé : on n'écrase rien
	}
	if err := fn(&d); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, owner+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // sans effet après le rename
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path(owner))
}

// read lit le fichier de owner (vide s'il n'existe pas encore).
func (s *Store) read(owner string) (data, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(owner)
}

func (s *Store) load(owner string) (data, error) {
	if !ownerRe.MatchString(owner) {
		return data{}, ErrBadOwner
	}
	raw, err := os.ReadFile(s.path(owner))
	if errors.Is(err, os.ErrNotExist) {
		return data{}, nil
	}
	if err != nil {
		return data{}, err
	}
	var d data
	if err := json.Unmarshal(raw, &d); err != nil {
		return data{}, fmt.Errorf("historique illisible (%s) : %w", s.path(owner), err)
	}
	return d, nil
}

func (s *Store) path(owner string) string { return filepath.Join(s.dir, owner+".json") }

// SaveQuiz enregistre un nouveau quiz (H1).
func (s *Store) SaveQuiz(owner, title string, questions []game.Question) (Quiz, error) {
	var q Quiz
	err := s.update(owner, func(d *data) error {
		q = Quiz{ID: strconv.Itoa(len(d.Quizzes) + 1), Title: title, Created: s.clock.Now(), Questions: questions}
		d.Quizzes = append(d.Quizzes, q)
		return nil
	})
	return q, err
}

// UpdateQuiz remplace les questions d'un quiz, si elles sont valides (H2, R16).
func (s *Store) UpdateQuiz(owner, id string, questions []game.Question) error {
	if err := game.ValidateQuestions(questions); err != nil {
		return err
	}
	return s.update(owner, func(d *data) error {
		i := slices.IndexFunc(d.Quizzes, func(q Quiz) bool { return q.ID == id })
		if i < 0 {
			return ErrNotFound
		}
		d.Quizzes[i].Questions = questions
		return nil
	})
}

// Quiz renvoie un quiz de owner.
func (s *Store) Quiz(owner, id string) (Quiz, error) {
	d, err := s.read(owner)
	if err != nil {
		return Quiz{}, err
	}
	i := slices.IndexFunc(d.Quizzes, func(q Quiz) bool { return q.ID == id })
	if i < 0 {
		return Quiz{}, ErrNotFound
	}
	return d.Quizzes[i], nil
}

// Quizzes renvoie les quiz de owner, les plus récents d'abord.
func (s *Store) Quizzes(owner string) ([]Quiz, error) {
	d, err := s.read(owner)
	slices.Reverse(d.Quizzes)
	return d.Quizzes, err
}

// SaveGame enregistre une partie terminée, datée de maintenant (H1).
func (s *Store) SaveGame(owner string, rec GameRecord) (GameRecord, error) {
	err := s.update(owner, func(d *data) error {
		rec.ID = strconv.Itoa(len(d.Games) + 1)
		rec.Finished = s.clock.Now()
		d.Games = append(d.Games, rec)
		return nil
	})
	return rec, err
}

// Game renvoie une partie de owner.
func (s *Store) Game(owner, id string) (GameRecord, error) {
	d, err := s.read(owner)
	if err != nil {
		return GameRecord{}, err
	}
	i := slices.IndexFunc(d.Games, func(g GameRecord) bool { return g.ID == id })
	if i < 0 {
		return GameRecord{}, ErrNotFound
	}
	return d.Games[i], nil
}

// Games renvoie les parties de owner, les plus récentes d'abord.
func (s *Store) Games(owner string) ([]GameRecord, error) {
	d, err := s.read(owner)
	slices.Reverse(d.Games)
	return d.Games, err
}
