package web

import (
	"bytes"
	"crypto/rand"
	"html"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"quiz/internal/game"
	"quiz/internal/history"
	"quiz/internal/store"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// htmlText : le HTML tel que l'utilisateur le lit (entités décodées).
func htmlText(s string) string { return html.UnescapeString(s) }

// full : un serveur avec historique, générateur factice et horloge factice.
type full struct {
	h     http.Handler
	store *store.Store
	hist  *history.Store
	gen   *fakeGen
	clock *fakeClock
}

func newFull(t *testing.T, maxGen int, opts ...game.Option) full {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)}
	hist, err := history.New(t.TempDir(), clock)
	if err != nil {
		t.Fatal(err)
	}
	f := full{store: store.New(rand.Reader, opts...), hist: hist, gen: &fakeGen{}, clock: clock}
	f.h = NewServer(Config{Store: f.store, Questions: questions, Generator: f.gen.generate,
		History: hist, MaxGenerationsPerHour: maxGen, Clock: clock})
	return f
}

var animA = &http.Cookie{Name: "animateur", Value: "0123456789abcdef0123456789abcdef"}
var animB = &http.Cookie{Name: "animateur", Value: "fedcba9876543210fedcba9876543210"}

// postPDFWith : comme postPDF, avec un cookie.
func postPDFWith(t *testing.T, h http.Handler, file []byte, n string, c *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("pdf", "cours.pdf")
	part.Write(file)
	w.WriteField("n", n)
	w.Close()
	req := httptest.NewRequest("POST", "/games/pdf", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.AddCookie(c)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

// create crée une partie (questions par défaut) pour l'animateur donné ; renvoie code et cookie hôte.
func (f full) create(t *testing.T, owner *http.Cookie) (string, *http.Cookie) {
	t.Helper()
	rr := send(f.h, "POST", "/games", url.Values{}, owner)
	code := strings.TrimPrefix(rr.Header().Get("Location"), "/host/")
	host := cookieNamed(rr, "host_"+code)
	if host == nil {
		t.Fatalf("pas de cookie hôte (status %d)", rr.Code)
	}
	return code, host
}

func (f full) join(t *testing.T, code, pseudo string) *http.Cookie {
	t.Helper()
	rr := send(f.h, "POST", "/join", url.Values{"code": {code}, "pseudo": {pseudo}})
	c := cookieNamed(rr, "player_"+code)
	if c == nil {
		t.Fatalf("join %q : status %d", pseudo, rr.Code)
	}
	return c
}

// playFullGame : le 1er joueur répond Quatre (juste), le 2e Trois (faux) à la n°0 ;
// personne à la n°1.
func (f full) playFullGame(t *testing.T, owner *http.Cookie, pseudos ...string) string {
	t.Helper()
	code, host := f.create(t, owner)
	players := map[string]*http.Cookie{}
	for _, p := range pseudos {
		players[p] = f.join(t, code, p)
	}
	send(f.h, "POST", "/host/"+code+"/start", url.Values{}, host)
	send(f.h, "POST", "/play/"+code+"/answer", url.Values{"question": {"0"}, "choice": {"1"}}, players[pseudos[0]])
	send(f.h, "POST", "/play/"+code+"/answer", url.Values{"question": {"0"}, "choice": {"0"}}, players[pseudos[1]])
	for i := 0; i < 3; i++ { // ouvre n°1, ferme n°1, Finished
		if rr := send(f.h, "POST", "/host/"+code+"/next", url.Values{}, host); rr.Code != http.StatusSeeOther {
			t.Fatalf("next %d : status %d", i, rr.Code)
		}
	}
	return code
}

// H1 : un cookie « animateur » (32 hexa, HttpOnly, longue durée) est posé à la première
// création de partie, puis réutilisé.
func TestOwnerCookie_H1(t *testing.T) {
	f := newFull(t, 10)
	rr := send(f.h, "POST", "/games", url.Values{})
	c := cookieNamed(rr, "animateur")
	if c == nil || !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(c.Value) || !c.HttpOnly || c.MaxAge < 30*24*3600 {
		t.Fatalf("cookie animateur = %+v, want 32 hexa, HttpOnly, au moins 30 jours", c)
	}
	again := send(f.h, "POST", "/games", url.Values{}, c)
	if cookieNamed(again, "animateur") != nil {
		t.Error("cookie animateur reposé alors qu'il existait déjà")
	}
}

// H1 + H3 : une partie terminée apparaît dans l'historique de SON animateur seulement,
// avec le détail par question.
func TestHistory_H1_H3(t *testing.T) {
	f := newFull(t, 10)
	code := f.playFullGame(t, animA, "Raph", "Léa")

	list := send(f.h, "GET", "/historique", nil, animA)
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), code) || !strings.Contains(list.Body.String(), "Raph") {
		t.Errorf("historique d'A : status %d, code %s présent = %v", list.Code, code, strings.Contains(list.Body.String(), code))
	}
	if other := send(f.h, "GET", "/historique", nil, animB).Body.String(); strings.Contains(other, code) {
		t.Error("l'animateur B voit la partie de A")
	}
	if none := send(f.h, "GET", "/historique", nil); none.Code != http.StatusOK || !strings.Contains(none.Body.String(), "Aucune partie") {
		t.Errorf("sans cookie : status %d, want 200 avec « Aucune partie »", none.Code)
	}

	detail := send(f.h, "GET", "/historique/parties/1", nil, animA)
	body := htmlText(detail.Body.String())
	for _, want := range []string{"Combien font 2 + 2 ?", "Bonne réponse : Quatre", "50 %", "Léa", "Trois"} {
		if !strings.Contains(body, want) {
			t.Errorf("détail sans %q", want)
		}
	}
	if rr := send(f.h, "GET", "/historique/parties/1", nil, animB); rr.Code != http.StatusNotFound {
		t.Errorf("détail vu par B : status %d, want 404", rr.Code)
	}
}

// H3 : export CSV exact (écrit à la main), téléchargeable.
func TestHistoryCSV_H3(t *testing.T) {
	f := newFull(t, 10)
	f.playFullGame(t, animA, "Raph", "=1+1")
	rr := send(f.h, "GET", "/historique/parties/1/csv", nil, animA)
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("Content-Type = %q, want text/csv", ct)
	}
	if cd := rr.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Errorf("Content-Disposition = %q, want attachment", cd)
	}
	// Le pseudo « =1+1 » est préfixé d'une apostrophe : sinon Excel l'exécuterait comme une formule.
	want := "question,pseudo,réponse,correct\n" +
		"Combien font 2 + 2 ?,Raph,Quatre,oui\n" +
		"Combien font 2 + 2 ?,'=1+1,Trois,non\n" +
		"Capitale de la France ?,Raph,,non\n" +
		"Capitale de la France ?,'=1+1,,non\n"
	if got := rr.Body.String(); got != want {
		t.Errorf("CSV =\n%s\nwant\n%s", got, want)
	}
	if rr := send(f.h, "GET", "/historique/parties/1/csv", nil, animB); rr.Code != http.StatusNotFound {
		t.Errorf("CSV vu par B : status %d, want 404", rr.Code)
	}
}

// H1 : un quiz généré est enregistré (titre = nom du fichier) et peut être relancé
// sans repayer l'IA ; seulement par son animateur.
func TestQuizLibrary_H1(t *testing.T) {
	f := newFull(t, 10)
	rr := postPDFWith(t, f.h, pdfBytes, "7", animA)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("PDF : status %d", rr.Code)
	}
	if !strings.Contains(send(f.h, "GET", "/historique", nil, animA).Body.String(), "cours") {
		t.Error("le quiz « cours » n'apparaît pas dans l'historique")
	}
	again := send(f.h, "POST", "/quizzes/1/play", url.Values{}, animA)
	if again.Code != http.StatusSeeOther || !strings.HasPrefix(again.Header().Get("Location"), "/host/") {
		t.Fatalf("relancer : status %d, Location %q", again.Code, again.Header().Get("Location"))
	}
	code := strings.TrimPrefix(again.Header().Get("Location"), "/host/")
	var n int
	_ = f.store.With(code, func(g *game.Game) error { n = g.QuestionCount(); return nil })
	if n != 2 || f.gen.calls != 1 {
		t.Errorf("nouvelle partie : %d question(s), IA appelée %d fois ; want 2, 1", n, f.gen.calls)
	}
	if rr := send(f.h, "POST", "/quizzes/1/play", url.Values{}, animB); rr.Code != http.StatusNotFound {
		t.Errorf("B relance le quiz de A : status %d, want 404", rr.Code)
	}
}

// H2 : l'hôte relit et corrige les questions en salle d'attente ; la correction est
// aussi enregistrée dans le quiz réutilisable.
func TestEditQuestions_H2(t *testing.T) {
	f := newFull(t, 10)
	rr := postPDFWith(t, f.h, pdfBytes, "7", animA)
	code := strings.TrimPrefix(rr.Header().Get("Location"), "/host/")
	host := cookieNamed(rr, "host_"+code)
	path := "/host/" + code + "/questions"

	page := send(f.h, "GET", path, nil, host)
	if page.Code != http.StatusOK || !strings.Contains(htmlText(page.Body.String()), `value="Question générée 1 ?"`) {
		t.Errorf("page de relecture : status %d, question pré-remplie absente", page.Code)
	}
	if rr := send(f.h, "GET", path, nil); rr.Code != http.StatusForbidden {
		t.Errorf("sans cookie hôte : status %d, want 403", rr.Code)
	}

	form := url.Values{"count": {"1"}, "q0_text": {"Corrigée ?"}, "q0_c0": {"x"}, "q0_c1": {""}, "q0_c2": {"y"}, "q0_c3": {""}, "q0_answer": {"2"}}
	if rr := send(f.h, "POST", path, form, host); rr.Code != http.StatusSeeOther {
		t.Fatalf("enregistrer : status %d ; %s", rr.Code, rr.Body.String())
	}
	// Les choix vides sont retirés : x, y ; la bonne réponse (case 2 = y) devient l'index 1.
	want := []game.Question{{Text: "Corrigée ?", Choices: []string{"x", "y"}, Answer: 1}}
	var got []game.Question
	_ = f.store.With(code, func(g *game.Game) error { got, _ = g.Questions(host.Value); return nil })
	if !reflect.DeepEqual(got, want) {
		t.Errorf("partie : %+v, want %+v", got, want)
	}
	if q, _ := f.hist.Quiz(animA.Value, "1"); !reflect.DeepEqual(q.Questions, want) {
		t.Errorf("quiz enregistré : %+v, want %+v", q.Questions, want)
	}

	bad := url.Values{"count": {"1"}, "q0_text": {"Q"}, "q0_c0": {"x"}, "q0_c1": {"y"}, "q0_c2": {""}, "q0_answer": {"2"}}
	if rr := send(f.h, "POST", path, bad, host); rr.Code != http.StatusBadRequest {
		t.Errorf("bonne réponse sur une case vide : status %d, want 400", rr.Code)
	}
}

// B2 : /games/{code}/version renvoie le compteur (vue hôte) ou les étapes (vue joueur) ;
// les pages contiennent l'adresse à surveiller ; le script est servi.
func TestVersionEndpoint_B2(t *testing.T) {
	f := newFull(t, 10)
	code, host := f.create(t, animA)
	raph := f.join(t, code, "Raph")
	f.join(t, code, "Léa")
	send(f.h, "POST", "/host/"+code+"/start", url.Values{}, host)
	read := func(q string) string {
		rr := send(f.h, "GET", "/games/"+code+"/version"+q, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("version%s : status %d", q, rr.Code)
		}
		return rr.Body.String()
	}
	hostV, playerV := read(""), read("?vue=joueur")
	send(f.h, "POST", "/play/"+code+"/answer", url.Values{"question": {"0"}, "choice": {"1"}}, raph)
	if read("") == hostV {
		t.Error("vue hôte : version inchangée après une réponse")
	}
	if read("?vue=joueur") != playerV {
		t.Error("vue joueur : version changée par la réponse d'un camarade")
	}
	if rr := send(f.h, "GET", "/games/ZZZZZZ/version", nil); rr.Code != http.StatusNotFound {
		t.Errorf("code inconnu : status %d, want 404", rr.Code)
	}
	if body := send(f.h, "GET", "/host/"+code, nil, host).Body.String(); !strings.Contains(body, `data-poll="/games/`+code+`/version"`) {
		t.Error("page hôte sans data-poll")
	}
	if body := send(f.h, "GET", "/play/"+code, nil, raph).Body.String(); !strings.Contains(htmlText(body), `data-poll="/games/`+code+`/version?vue=joueur"`) {
		t.Error("page joueur sans data-poll vue joueur")
	}
	if rr := send(f.h, "GET", "/static/poll.js", nil); rr.Code != http.StatusOK {
		t.Errorf("poll.js : status %d", rr.Code)
	}
}

// Coût : au plus N générations par heure (429 au-delà, l'IA n'est pas appelée) ;
// un formulaire invalide ne consomme rien ; le compteur se libère après une heure.
func TestRateLimit_C1(t *testing.T) {
	f := newFull(t, 2)
	if rr := postPDFWith(t, f.h, []byte("pas un pdf"), "7", animA); rr.Code != http.StatusBadRequest {
		t.Fatalf("formulaire invalide : status %d", rr.Code)
	}
	for i := 0; i < 2; i++ {
		if rr := postPDFWith(t, f.h, pdfBytes, "7", animA); rr.Code != http.StatusSeeOther {
			t.Fatalf("génération %d : status %d", i+1, rr.Code)
		}
	}
	if rr := postPDFWith(t, f.h, pdfBytes, "7", animA); rr.Code != http.StatusTooManyRequests {
		t.Errorf("3e génération : status %d, want 429", rr.Code)
	}
	if f.gen.calls != 2 {
		t.Errorf("IA appelée %d fois, want 2", f.gen.calls)
	}
	f.clock.Advance(time.Hour + time.Second)
	if rr := postPDFWith(t, f.h, pdfBytes, "7", animA); rr.Code != http.StatusSeeOther {
		t.Errorf("après une heure : status %d, want 303", rr.Code)
	}
}

// B1 : la page hôte affiche le temps restant pendant une question.
func TestTimerDisplay_B1(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)}
	f := newFull(t, 10, game.WithTimer(clock, 20*time.Second))
	code, host := f.create(t, animA)
	f.join(t, code, "Raph")
	send(f.h, "POST", "/host/"+code+"/start", url.Values{}, host)
	clock.Advance(5 * time.Second)
	body := send(f.h, "GET", "/host/"+code, nil, host).Body.String()
	if !strings.Contains(body, `data-seconds="15"`) {
		t.Error("page hôte sans data-seconds=\"15\" (15 s restantes)")
	}
}
