// Package history garde les quiz et les parties terminées de chaque animateur, en JSON.
package history

import (
	"errors"
	"time"

	"quiz/internal/game"
)

var (
	ErrNotFound = errors.New("stub")
	ErrBadOwner = errors.New("stub")
)

type Quiz struct {
	ID        string
	Title     string
	Created   time.Time
	Questions []game.Question
}

type GameRecord struct {
	ID          string
	Code        string
	QuizTitle   string
	Finished    time.Time
	Leaderboard []game.Entry
	Report      []game.QuestionReport
}

type Store struct{}

// Stubs, seront écrits à l'étape VERT.
func New(dir string, clock game.Clock) (*Store, error)                          { return &Store{}, nil }
func (s *Store) SaveQuiz(owner, title string, qs []game.Question) (Quiz, error) { return Quiz{}, nil }
func (s *Store) UpdateQuiz(owner, id string, qs []game.Question) error          { return nil }
func (s *Store) Quiz(owner, id string) (Quiz, error)                            { return Quiz{}, nil }
func (s *Store) Quizzes(owner string) ([]Quiz, error)                           { return nil, nil }
func (s *Store) SaveGame(owner string, rec GameRecord) (GameRecord, error)      { return GameRecord{}, nil }
func (s *Store) Game(owner, id string) (GameRecord, error)                      { return GameRecord{}, nil }
func (s *Store) Games(owner string) ([]GameRecord, error)                       { return nil, nil }
