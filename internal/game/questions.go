package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// ErrInvalidQuiz : le fichier de questions est refusé (R16).
var ErrInvalidQuiz = errors.New("fichier de questions invalide")

// Nombre de choix autorisés par question (R16).
const (
	minChoices = 2
	maxChoices = 4
)

// LoadQuestions lit un tableau JSON de questions et refuse tout fichier invalide (R16).
func LoadQuestions(r io.Reader) ([]Question, error) {
	// Answer est un pointeur : on distingue « absent » (nil) de « 0 ».
	var raw []struct {
		Text    string   `json:"text"`
		Choices []string `json:"choices"`
		Answer  *int     `json:"answer"`
	}
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields() // une faute de frappe ("anwser") est une erreur, pas un champ ignoré
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("%w : JSON illisible : %v", ErrInvalidQuiz, err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("%w : aucune question", ErrInvalidQuiz)
	}
	questions := make([]Question, len(raw))
	for i, q := range raw {
		n := i + 1 // numéro pour un humain
		if strings.TrimSpace(q.Text) == "" {
			return nil, fmt.Errorf("%w : question %d : texte vide", ErrInvalidQuiz, n)
		}
		if len(q.Choices) < minChoices || len(q.Choices) > maxChoices {
			return nil, fmt.Errorf("%w : question %d : %d choix (il en faut %d à %d)", ErrInvalidQuiz, n, len(q.Choices), minChoices, maxChoices)
		}
		for j, c := range q.Choices {
			if strings.TrimSpace(c) == "" {
				return nil, fmt.Errorf("%w : question %d : choix %d vide", ErrInvalidQuiz, n, j+1)
			}
		}
		if q.Answer == nil {
			return nil, fmt.Errorf("%w : question %d : bonne réponse manquante", ErrInvalidQuiz, n)
		}
		if *q.Answer < 0 || *q.Answer >= len(q.Choices) {
			return nil, fmt.Errorf("%w : question %d : bonne réponse %d hors limites (0 à %d)", ErrInvalidQuiz, n, *q.Answer, len(q.Choices)-1)
		}
		questions[i] = Question{Text: q.Text, Choices: q.Choices, Answer: *q.Answer}
	}
	return questions, nil
}
