// Package store garde les parties en mémoire.
package store

import (
	"errors"
	"io"

	"quiz/internal/game"
)

// ErrGameNotFound : stub.
var ErrGameNotFound = errors.New("stub")

// Store : stub, sera écrit à l'étape VERT.
type Store struct{}

func New(rnd io.Reader) *Store                                     { return &Store{} }
func (s *Store) Create(q []game.Question) (string, string, error)  { return "", "", nil }
func (s *Store) Join(code, pseudo string) (string, string, error)  { return "", "", nil }
func (s *Store) With(code string, fn func(*game.Game) error) error { return nil }
func (s *Store) Count() int                                        { return -1 }
