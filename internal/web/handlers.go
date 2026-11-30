// Package web : handlers HTTP et pages HTML.
package web

import (
	"net/http"

	"quiz/internal/game"
	"quiz/internal/store"
)

// New : stub, sera écrit à l'étape VERT.
func New(s *store.Store, questions []game.Question) http.Handler { return http.NotFoundHandler() }
