// Package store garde les parties en mémoire et sérialise les accès concurrents.
package store

import (
	"errors"
	"io"
	"sync"
	"time"

	"quiz/internal/game"
)

// ErrGameNotFound : aucune partie n'a ce code (R5).
var ErrGameNotFound = errors.New("partie introuvable")

// Store : toutes les parties, protégées par un seul verrou.
// shortcut: un verrou global pour toutes les parties ; suffit pour une classe, à découper
// (un verrou par partie) si des centaines de parties tournent en même temps.
type Store struct {
	mu    sync.Mutex
	games map[string]*game.Game
	rnd   io.Reader // source aléatoire (crypto/rand en vrai, octets fixes en test)
}

// New crée un store vide qui tire son aléatoire de rnd.
func New(rnd io.Reader, opts ...game.Option) *Store {
	return &Store{games: map[string]*game.Game{}, rnd: rnd}
}

// Create crée une partie en Lobby avec un code unique (R1, R2, R4) et renvoie
// son code et le token hôte secret (R3).
func (s *Store) Create(questions []game.Question) (code, hostToken string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	code, err = game.UniqueCode(s.rnd, func(c string) bool { _, ok := s.games[c]; return ok })
	if err != nil {
		return "", "", err
	}
	hostToken, err = game.NewToken(s.rnd)
	if err != nil {
		return "", "", err
	}
	s.games[code] = game.NewGame(code, hostToken, questions)
	return code, hostToken, nil
}

// Join fait rejoindre pseudo à la partie code (R5, R6). Renvoie le code normalisé et le token joueur.
func (s *Store) Join(code, pseudo string) (gameCode, token string, err error) {
	err = s.With(code, func(g *game.Game) error {
		gameCode = g.Code()
		token, err = g.Join(pseudo, s.rnd)
		return err
	})
	if err != nil {
		return "", "", err
	}
	return gameCode, token, nil
}

// With appelle fn sur la partie code, verrou pris : un seul appel à la fois (R11).
func (s *Store) With(code string, fn func(*game.Game) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.games[game.NormalizeCode(code)]
	if !ok {
		return ErrGameNotFound
	}
	return fn(g)
}

// Stubs, seront écrits à l'étape VERT.
func (s *Store) UseClock(c game.Clock)           {}
func (s *Store) Prune(maxIdle time.Duration) int { return -1 }

// Count renvoie le nombre de parties.
func (s *Store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.games)
}
