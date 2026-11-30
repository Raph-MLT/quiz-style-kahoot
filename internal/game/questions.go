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
		if err := checkQuestion(i+1, q.Text, q.Choices, q.Answer); err != nil {
			return nil, err
		}
		questions[i] = Question{Text: q.Text, Choices: q.Choices, Answer: *q.Answer}
	}
	return questions, nil
}

// ValidateQuestions applique les règles de R16 à des questions venues d'ailleurs
// que d'un fichier (par exemple générées à partir d'un PDF).
func ValidateQuestions(questions []Question) error {
	if len(questions) == 0 {
		return fmt.Errorf("%w : aucune question", ErrInvalidQuiz)
	}
	for i, q := range questions {
		if err := checkQuestion(i+1, q.Text, q.Choices, &q.Answer); err != nil {
			return err
		}
	}
	return nil
}

// checkQuestion vérifie une question ; n est son numéro pour un humain (à partir de 1).
func checkQuestion(n int, text string, choices []string, answer *int) error {
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("%w : question %d : texte vide", ErrInvalidQuiz, n)
	}
	if len(choices) < minChoices || len(choices) > maxChoices {
		return fmt.Errorf("%w : question %d : %d choix (il en faut %d à %d)", ErrInvalidQuiz, n, len(choices), minChoices, maxChoices)
	}
	for j, c := range choices {
		if strings.TrimSpace(c) == "" {
			return fmt.Errorf("%w : question %d : choix %d vide", ErrInvalidQuiz, n, j+1)
		}
	}
	if answer == nil {
		return fmt.Errorf("%w : question %d : bonne réponse manquante", ErrInvalidQuiz, n)
	}
	if *answer < 0 || *answer >= len(choices) {
		return fmt.Errorf("%w : question %d : bonne réponse %d hors limites (0 à %d)", ErrInvalidQuiz, n, *answer, len(choices)-1)
	}
	return nil
}
