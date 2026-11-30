package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"quiz/internal/game"
	"quiz/internal/store"
)

var pdfBytes = []byte("%PDF-1.4\ncours de test")

// fakeGen remplace l'IA : il note ce qu'il reçoit et renvoie des questions toutes prêtes.
type fakeGen struct {
	calls int
	pdf   []byte
	n     int
	err   error
}

func (f *fakeGen) generate(_ context.Context, pdf []byte, n int) ([]game.Question, error) {
	f.calls++
	f.pdf, f.n = pdf, n
	if f.err != nil {
		return nil, f.err
	}
	return []game.Question{
		{Text: "Question générée 1 ?", Choices: []string{"oui", "non"}, Answer: 0},
		{Text: "Question générée 2 ?", Choices: []string{"a", "b", "c"}, Answer: 2},
	}, nil
}

// postPDF envoie le formulaire multipart (fichier "pdf" seulement si file != nil, champ "n").
func postPDF(t *testing.T, h http.Handler, file []byte, n string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if file != nil {
		part, err := w.CreateFormFile("pdf", "cours.pdf")
		if err != nil {
			t.Fatal(err)
		}
		part.Write(file)
	}
	w.WriteField("n", n)
	w.Close()
	req := httptest.NewRequest("POST", "/games/pdf", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

// L'accueil ne montre le formulaire PDF que si un générateur est configuré.
func TestHome_PDFForm(t *testing.T) {
	without := send(New(store.New(rand.Reader), questions), "GET", "/", nil).Body.String()
	if strings.Contains(without, `action="/games/pdf"`) {
		t.Error("formulaire PDF affiché sans générateur")
	}
	f := &fakeGen{}
	with := send(NewWithGenerator(store.New(rand.Reader), questions, f.generate), "GET", "/", nil).Body.String()
	for _, want := range []string{`action="/games/pdf"`, `enctype="multipart/form-data"`, `name="pdf"`, `name="n"`} {
		if !strings.Contains(with, want) {
			t.Errorf("formulaire PDF sans %s", want)
		}
	}
}

// Un PDF valide : l'IA reçoit le fichier exact et le nombre demandé, puis la partie est
// créée avec les questions générées, et l'hôte est redirigé avec son cookie.
func TestCreateFromPDF_OK(t *testing.T) {
	s := store.New(rand.Reader)
	f := &fakeGen{}
	rr := postPDF(t, NewWithGenerator(s, questions, f.generate), pdfBytes, "7")
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303 ; page : %s", rr.Code, rr.Body.String())
	}
	if f.calls != 1 || !bytes.Equal(f.pdf, pdfBytes) || f.n != 7 {
		t.Errorf("générateur : %d appel(s), pdf identique = %v, n = %d ; want 1, true, 7", f.calls, bytes.Equal(f.pdf, pdfBytes), f.n)
	}
	code := strings.TrimPrefix(rr.Header().Get("Location"), "/host/")
	if c := cookieNamed(rr, "host_"+code); c == nil || !c.HttpOnly {
		t.Errorf("cookie hôte = %+v", c)
	}
	var count int
	if err := s.With(code, func(g *game.Game) error { count = g.QuestionCount(); return nil }); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("QuestionCount() = %d, want 2 (les questions générées)", count)
	}
}

// Entrées invalides : 400, l'IA n'est PAS appelée (pas de coût), aucune partie créée.
func TestCreateFromPDF_BadInput(t *testing.T) {
	tests := []struct {
		name string
		file []byte
		n    string
	}{
		{"pas un PDF", []byte("bonjour, je suis un .txt"), "10"},
		{"fichier vide", []byte{}, "10"},
		{"pas de fichier", nil, "10"},
		{"4 questions (minimum 5)", pdfBytes, "4"},
		{"16 questions (maximum 15)", pdfBytes, "16"},
		{"nombre illisible", pdfBytes, "dix"},
		{"nombre absent", pdfBytes, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := store.New(rand.Reader)
			f := &fakeGen{}
			rr := postPDF(t, NewWithGenerator(s, questions, f.generate), tc.file, tc.n)
			if rr.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rr.Code)
			}
			if f.calls != 0 || s.Count() != 0 {
				t.Errorf("générateur appelé %d fois, %d partie(s) créée(s) ; want 0, 0", f.calls, s.Count())
			}
		})
	}
	t.Run("limites acceptées : 5 et 15", func(t *testing.T) {
		for _, n := range []string{"5", "15"} {
			f := &fakeGen{}
			if rr := postPDF(t, NewWithGenerator(store.New(rand.Reader), questions, f.generate), pdfBytes, n); rr.Code != http.StatusSeeOther {
				t.Errorf("n = %s : status %d, want 303", n, rr.Code)
			}
		}
	})
}

// Fichier trop gros : 413, l'IA n'est pas appelée.
func TestCreateFromPDF_TooBig(t *testing.T) {
	f := &fakeGen{}
	big := append(append([]byte{}, pdfBytes...), make([]byte, maxPDFBytes)...)
	rr := postPDF(t, NewWithGenerator(store.New(rand.Reader), questions, f.generate), big, "10")
	if rr.Code != http.StatusRequestEntityTooLarge || f.calls != 0 {
		t.Errorf("status = %d, appels = %d ; want 413, 0", rr.Code, f.calls)
	}
}

// L'IA échoue : 502 avec un message lisible, aucune partie créée.
func TestCreateFromPDF_GeneratorFails(t *testing.T) {
	s := store.New(rand.Reader)
	f := &fakeGen{err: errors.New("panne de l'IA")}
	rr := postPDF(t, NewWithGenerator(s, questions, f.generate), pdfBytes, "10")
	if rr.Code != http.StatusBadGateway || !strings.Contains(rr.Body.String(), "génération du quiz a échoué") {
		t.Errorf("status = %d, want 502 avec « génération du quiz a échoué »", rr.Code)
	}
	if s.Count() != 0 {
		t.Errorf("Count() = %d, want 0", s.Count())
	}
}

// Sans générateur (pas de clé API) : 503.
func TestCreateFromPDF_Disabled(t *testing.T) {
	rr := postPDF(t, New(store.New(rand.Reader), questions), pdfBytes, "10")
	if rr.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rr.Code)
	}
}

// countingReader compte les octets lus par le serveur.
type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	k, err := c.r.Read(p)
	c.n += k
	return k, err
}

// Envoi énorme (40 Mo) : le serveur arrête de lire tôt (MaxBytesReader), sans tout
// charger. Sinon, un envoi de plusieurs Go remplirait la mémoire ou le disque.
func TestCreateFromPDF_StopsReadingHugeUpload(t *testing.T) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("pdf", "enorme.pdf")
	part.Write(pdfBytes)
	part.Write(make([]byte, 40<<20))
	w.WriteField("n", "10")
	w.Close()
	cr := &countingReader{r: &body}
	req := httptest.NewRequest("POST", "/games/pdf", cr)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rr := httptest.NewRecorder()
	NewWithGenerator(store.New(rand.Reader), questions, (&fakeGen{}).generate).ServeHTTP(rr, req)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", rr.Code)
	}
	if limit := maxPDFBytes + 2<<20; cr.n > limit {
		t.Errorf("le serveur a lu %d octets, want au plus %d", cr.n, limit)
	}
}
