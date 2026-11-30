package game

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

// R16 : un fichier valide donne exactement les questions écrites.
func TestLoadQuestions_R16_Valid(t *testing.T) {
	in := `[
		{"text": "2 + 2 ?", "choices": ["3", "4"], "answer": 1},
		{"text": "Couleur du ciel ?", "choices": ["Rouge", "Vert", "Jaune", "Bleu"], "answer": 3}
	]`
	got, err := LoadQuestions(strings.NewReader(in))
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	want := []Question{
		{Text: "2 + 2 ?", Choices: []string{"3", "4"}, Answer: 1},
		{Text: "Couleur du ciel ?", Choices: []string{"Rouge", "Vert", "Jaune", "Bleu"}, Answer: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LoadQuestions =\n%+v\nwant\n%+v", got, want)
	}
}

// R16 : tout fichier invalide est refusé avec ErrInvalidQuiz et un message clair
// (qui dit quelle question pose problème et pourquoi).
func TestLoadQuestions_R16_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantMsg string // morceau de texte attendu dans le message
	}{
		{"JSON cassé", `[{"text": `, "JSON"},
		{"0 question", `[]`, "aucune question"},
		{"null", `null`, "aucune question"},
		{"0 choix", `[{"text": "Q", "choices": [], "answer": 0}]`, "question 1 : 0 choix"},
		{"1 seul choix", `[{"text": "Q", "choices": ["a"], "answer": 0}]`, "question 1 : 1 choix"},
		{"5 choix", `[{"text": "Q", "choices": ["a","b","c","d","e"], "answer": 0}]`, "question 1 : 5 choix"},
		{"bonne réponse négative", `[{"text": "Q", "choices": ["a","b"], "answer": -1}]`, "question 1 : bonne réponse -1 hors limites"},
		{"bonne réponse = nombre de choix", `[{"text": "Q", "choices": ["a","b"], "answer": 2}]`, "question 1 : bonne réponse 2 hors limites"},
		{"bonne réponse absente", `[{"text": "Q", "choices": ["a","b"]}]`, "question 1 : bonne réponse manquante"},
		{"texte vide", `[{"text": "  ", "choices": ["a","b"], "answer": 0}]`, "question 1 : texte vide"},
		{"choix vide", `[{"text": "Q", "choices": ["a"," "], "answer": 0}]`, "question 1 : choix 2 vide"},
		{"erreur dans la 2e question", `[{"text": "Q", "choices": ["a","b"], "answer": 0},
			{"text": "Q2", "choices": ["a"], "answer": 0}]`, "question 2 : 1 choix"},
		{"champ mal orthographié", `[{"text": "Q", "choices": ["a","b"], "anwser": 0}]`, "anwser"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LoadQuestions(strings.NewReader(tc.in))
			if !errors.Is(err, ErrInvalidQuiz) {
				t.Fatalf("err = %v, want ErrInvalidQuiz", err)
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("message = %q, doit contenir %q", err.Error(), tc.wantMsg)
			}
			if got != nil {
				t.Errorf("questions = %+v, want nil", got)
			}
		})
	}
}

// R16 : limites acceptées : 2 choix avec la bonne réponse à l'index 0, 4 choix avec la bonne réponse à l'index 3.
func TestLoadQuestions_R16_Limits(t *testing.T) {
	in := `[{"text": "A", "choices": ["x","y"], "answer": 0},
		{"text": "B", "choices": ["w","x","y","z"], "answer": 3}]`
	got, err := LoadQuestions(strings.NewReader(in))
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	if len(got) != 2 || got[0].Answer != 0 || got[1].Answer != 3 {
		t.Errorf("LoadQuestions = %+v, want 2 questions (answer 0 et 3)", got)
	}
}

// R16 : le vrai fichier questions.json livré avec le projet est valide.
func TestQuestionsFile_R16_IsValid(t *testing.T) {
	f, err := os.Open("../../questions.json")
	if err != nil {
		t.Fatalf("ouverture : %v", err)
	}
	defer f.Close()
	got, err := LoadQuestions(f)
	if err != nil {
		t.Fatalf("questions.json invalide : %v", err)
	}
	if len(got) < 3 {
		t.Errorf("questions.json contient %d questions, want au moins 3", len(got))
	}
}

// R16 : ValidateQuestions applique les mêmes règles à des questions déjà en mémoire
// (celles générées à partir d'un PDF).
func TestValidateQuestions_R16(t *testing.T) {
	ok := Question{Text: "Q", Choices: []string{"a", "b"}, Answer: 1}
	tests := []struct {
		name    string
		in      []Question
		wantMsg string // "" : valide
	}{
		{"valide", []Question{ok, {Text: "Q2", Choices: []string{"a", "b", "c", "d"}, Answer: 3}}, ""},
		{"aucune question", nil, "aucune question"},
		{"1 seul choix", []Question{{Text: "Q", Choices: []string{"a"}, Answer: 0}}, "question 1 : 1 choix"},
		{"bonne réponse hors limites en 2e question", []Question{ok, {Text: "Q2", Choices: []string{"a", "b"}, Answer: 5}}, "question 2 : bonne réponse 5 hors limites"},
		{"bonne réponse négative", []Question{{Text: "Q", Choices: []string{"a", "b"}, Answer: -1}}, "question 1 : bonne réponse -1 hors limites"},
		{"texte vide", []Question{{Text: " ", Choices: []string{"a", "b"}}}, "question 1 : texte vide"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateQuestions(tc.in)
			if tc.wantMsg == "" {
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, ErrInvalidQuiz) || !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("err = %v, want ErrInvalidQuiz contenant %q", err, tc.wantMsg)
			}
		})
	}
}
