// Package quizgen génère des questions de quiz à partir d'un cours en PDF, avec l'API Claude.
package quizgen

import (
	"context"
	"errors"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"quiz/internal/game"
)

// Generator : stub.
type Generator func(ctx context.Context, pdf []byte, n int) ([]game.Question, error)

var (
	ErrRefused   = errors.New("stub")
	ErrTruncated = errors.New("stub")
)

// New : stub, sera écrit à l'étape VERT.
func New(client anthropic.Client) Generator {
	return func(context.Context, []byte, int) ([]game.Question, error) { return nil, nil }
}
