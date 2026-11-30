package web

import (
	"net/http"

	"quiz/internal/game"
	"quiz/internal/history"
	"quiz/internal/store"
)

// Config : stub, sera écrit à l'étape VERT.
type Config struct {
	Store                 *store.Store
	Questions             []game.Question
	Generator             Generator
	History               *history.Store
	MaxGenerationsPerHour int
	Clock                 game.Clock
}

func NewServer(c Config) http.Handler { return NewWithGenerator(c.Store, c.Questions, c.Generator) }
