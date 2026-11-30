package game

import (
	"errors"
	"io"
)

// ErrInvalidQuiz : stub.
var ErrInvalidQuiz = errors.New("stub")

// LoadQuestions : stub, sera écrit à l'étape VERT.
func LoadQuestions(r io.Reader) ([]Question, error) { return nil, nil }
