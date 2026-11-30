package quizgen

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"quiz/internal/game"
)

var fakePDF = []byte("%PDF-1.4 cours de test")

// fakeAPI imite l'API Claude : elle garde la dernière requête reçue et répond
// avec un message dont le texte est replyTx (aucun appel réel, aucun coût).
type fakeAPI struct {
	body    map[string]any
	header  http.Header
	status  int
	stop    string
	replyTx string
}

func (f *fakeAPI) start(t *testing.T) Generator {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &f.body)
		f.header = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		if f.status != 0 {
			w.WriteHeader(f.status)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"api_error","message":"boom"}}`))
			return
		}
		stop := f.stop
		if stop == "" {
			stop = "end_turn"
		}
		resp := map[string]any{
			"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
			"content":     []any{map[string]any{"type": "text", "text": f.replyTx}},
			"stop_reason": stop,
			"usage":       map[string]any{"input_tokens": 1, "output_tokens": 1},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("cle-de-test"), option.WithMaxRetries(0))
	return New(client)
}

const threeQuestions = `{"questions":[
 {"text":"Q1 ?","choices":["a","b"],"answer":1},
 {"text":"Q2 ?","choices":["a","b","c"],"answer":0},
 {"text":"Q3 ?","choices":["a","b","c","d"],"answer":3}]}`

// La requête envoyée : bon modèle, PDF en base64 dans un bloc document, nombre de
// questions dans la consigne, sortie JSON imposée par un schéma, fallback en cas de refus.
func TestGenerate_Request(t *testing.T) {
	f := &fakeAPI{replyTx: threeQuestions}
	gen := f.start(t)
	if _, err := gen(context.Background(), fakePDF, 3); err != nil {
		t.Fatalf("err = %v", err)
	}
	if got := f.body["model"]; got != "claude-opus-5-5" {
		t.Errorf("model = %v, want claude-opus-5-5", got)
	}
	content := f.body["messages"].([]any)[0].(map[string]any)["content"].([]any)
	doc := content[0].(map[string]any)
	src := doc["source"].(map[string]any)
	if doc["type"] != "document" || src["media_type"] != "application/pdf" ||
		src["data"] != base64.StdEncoding.EncodeToString(fakePDF) {
		t.Errorf("1er bloc = %v, want le PDF en base64 dans un bloc document", doc)
	}
	prompt := content[1].(map[string]any)["text"].(string)
	if !strings.Contains(prompt, "exactement 3 questions") {
		t.Errorf("consigne sans « exactement 3 questions » : %q", prompt)
	}
	format := f.body["output_config"].(map[string]any)["format"].(map[string]any)
	if format["type"] != "json_schema" || format["schema"] == nil {
		t.Errorf("output_config.format = %v, want un json_schema", format)
	}
	if f.body["fallbacks"] != "default" || !strings.Contains(f.header.Get("anthropic-beta"), "server-side-fallback-2026-07-01") {
		t.Errorf("fallbacks = %v, beta = %q", f.body["fallbacks"], f.header.Get("anthropic-beta"))
	}
}

// La réponse : les questions sont renvoyées telles quelles ; s'il y en a trop, on coupe à n.
func TestGenerate_Questions(t *testing.T) {
	all := []game.Question{
		{Text: "Q1 ?", Choices: []string{"a", "b"}, Answer: 1},
		{Text: "Q2 ?", Choices: []string{"a", "b", "c"}, Answer: 0},
		{Text: "Q3 ?", Choices: []string{"a", "b", "c", "d"}, Answer: 3},
	}
	tests := []struct {
		name string
		n    int
		want []game.Question
	}{
		{"exactement n", 3, all},
		{"trop de questions : coupé à n", 2, all[:2]},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gen := (&fakeAPI{replyTx: threeQuestions}).start(t)
			got, err := gen(context.Background(), fakePDF, tc.n)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("questions =\n%+v\nwant\n%+v", got, tc.want)
			}
		})
	}
}

// Tout ce qui ne donne pas un quiz valide est une erreur, et aucune question n'est renvoyée.
func TestGenerate_Errors(t *testing.T) {
	tests := []struct {
		name    string
		api     fakeAPI
		wantErr error // nil : une erreur quelconque suffit
	}{
		{"bonne réponse hors limites (R16)", fakeAPI{replyTx: `{"questions":[{"text":"Q","choices":["a","b"],"answer":2}]}`}, game.ErrInvalidQuiz},
		{"une seule réponse possible (R16)", fakeAPI{replyTx: `{"questions":[{"text":"Q","choices":["a"],"answer":0}]}`}, game.ErrInvalidQuiz},
		{"aucune question", fakeAPI{replyTx: `{"questions":[]}`}, game.ErrInvalidQuiz},
		{"refus de l'IA", fakeAPI{replyTx: "", stop: "refusal"}, ErrRefused},
		{"réponse coupée (max_tokens)", fakeAPI{replyTx: `{"questions":[{"text":"Q`, stop: "max_tokens"}, ErrTruncated},
		{"texte qui n'est pas du JSON", fakeAPI{replyTx: "Voici votre quiz !"}, nil},
		{"erreur serveur 500", fakeAPI{status: 500}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gen := tc.api.start(t)
			got, err := gen(context.Background(), fakePDF, 5)
			if err == nil {
				t.Fatal("err = nil, want une erreur")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
			if got != nil {
				t.Errorf("questions = %+v, want nil", got)
			}
		})
	}
}
