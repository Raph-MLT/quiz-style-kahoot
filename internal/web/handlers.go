// Package web : handlers HTTP et pages HTML (aucune règle métier ici : tout passe par game).
package web

import (
	"context"
	"embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"quiz/internal/game"
	"quiz/internal/store"
)

//go:embed templates/*.html static/*
var files embed.FS

// errBadForm : un champ de formulaire n'est pas un nombre.
var errBadForm = errors.New("formulaire invalide")

type server struct {
	store     *store.Store
	questions []game.Question
	tmpl      *template.Template
}

// Stubs (PDF), seront écrits à l'étape VERT.
type Generator func(ctx context.Context, pdf []byte, n int) ([]game.Question, error)

const maxPDFBytes = 20 << 20

func NewWithGenerator(s *store.Store, questions []game.Question, gen Generator) http.Handler {
	return New(s, questions)
}

// New renvoie le routeur HTTP du quiz.
func New(s *store.Store, questions []game.Question) http.Handler {
	srv := &server{
		store:     s,
		questions: questions,
		tmpl:      template.Must(template.ParseFS(files, "templates/*.html")),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", srv.home)
	mux.HandleFunc("POST /games", srv.createGame)
	mux.HandleFunc("POST /join", srv.join)
	mux.HandleFunc("GET /host/{code}", srv.hostView)
	mux.HandleFunc("POST /host/{code}/start", srv.hostAction((*game.Game).Start))
	mux.HandleFunc("POST /host/{code}/next", srv.hostAction((*game.Game).Next))
	mux.HandleFunc("GET /play/{code}", srv.playView)
	mux.HandleFunc("POST /play/{code}/answer", srv.answer)
	mux.HandleFunc("GET /games/{code}/leaderboard", srv.leaderboard)
	mux.Handle("GET /static/", http.FileServerFS(files))
	return mux
}

func (s *server) home(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "home.html", nil)
}

func (s *server) createGame(w http.ResponseWriter, r *http.Request) {
	code, host, err := s.store.Create(s.questions)
	if err != nil {
		s.fail(w, err)
		return
	}
	setCookie(w, "host_"+code, host)
	http.Redirect(w, r, "/host/"+code, http.StatusSeeOther)
}

func (s *server) join(w http.ResponseWriter, r *http.Request) {
	code, token, err := s.store.Join(r.FormValue("code"), r.FormValue("pseudo"))
	if err != nil {
		s.fail(w, err)
		return
	}
	setCookie(w, "player_"+code, token)
	http.Redirect(w, r, "/play/"+code, http.StatusSeeOther)
}

// hostAction : Start ou Next, avec le token du cookie hôte (R14 vérifié par game).
func (s *server) hostAction(action func(*game.Game, string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := game.NormalizeCode(r.PathValue("code"))
		token := cookieValue(r, "host_"+code)
		err := s.store.With(code, func(g *game.Game) error { return action(g, token) })
		if err != nil {
			s.fail(w, err)
			return
		}
		http.Redirect(w, r, "/host/"+code, http.StatusSeeOther)
	}
}

func (s *server) hostView(w http.ResponseWriter, r *http.Request) {
	code := game.NormalizeCode(r.PathValue("code"))
	token := cookieValue(r, "host_"+code)
	var p page
	err := s.store.With(code, func(g *game.Game) error {
		if !g.IsHost(token) {
			return game.ErrNotHost
		}
		p = newPage(g)
		return nil
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, http.StatusOK, "host.html", p)
}

func (s *server) playView(w http.ResponseWriter, r *http.Request) {
	code := game.NormalizeCode(r.PathValue("code"))
	token := cookieValue(r, "player_"+code)
	var p page
	err := s.store.With(code, func(g *game.Game) error {
		pseudo, ok := g.PseudoOf(token)
		if !ok {
			return game.ErrUnknownPlayer
		}
		p = newPage(g)
		p.Pseudo = pseudo
		p.MyChoice, p.Answered = g.AnswerOf(token)
		return nil
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, http.StatusOK, "play.html", p)
}

func (s *server) answer(w http.ResponseWriter, r *http.Request) {
	code := game.NormalizeCode(r.PathValue("code"))
	token := cookieValue(r, "player_"+code)
	question, err1 := strconv.Atoi(r.FormValue("question"))
	choice, err2 := strconv.Atoi(r.FormValue("choice"))
	err := s.store.With(code, func(g *game.Game) error {
		if _, ok := g.PseudoOf(token); !ok {
			return game.ErrUnknownPlayer // l'identité d'abord, puis le formulaire
		}
		if err1 != nil || err2 != nil {
			return errBadForm
		}
		return g.Answer(token, question, choice)
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	http.Redirect(w, r, "/play/"+code, http.StatusSeeOther)
}

func (s *server) leaderboard(w http.ResponseWriter, r *http.Request) {
	var p page
	err := s.store.With(r.PathValue("code"), func(g *game.Game) error { p = newPage(g); return nil })
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, http.StatusOK, "leaderboard.html", p)
}

// page : tout ce qu'un template peut afficher. La bonne réponse n'y est que si la
// question est fermée (RevealedAnswer).
type page struct {
	Code        string
	State       string // "lobby", "question", "closed", "finished"
	Players     []string
	QIndex      int // index de la question (envoyé dans le formulaire)
	QNum        int // numéro pour un humain (QIndex + 1)
	QCount      int
	Question    string
	Choices     []string
	AnswerCount int
	Correct     int // 0 tant que la question n'est pas fermée
	Leaderboard []game.Entry
	Pseudo      string
	Answered    bool
	MyChoice    int
	Message     string
}

func newPage(g *game.Game) page {
	p := page{
		Code:        g.Code(),
		State:       stateName(g.State()),
		Players:     g.Players(),
		QIndex:      g.CurrentQuestion(),
		QNum:        g.CurrentQuestion() + 1,
		QCount:      g.QuestionCount(),
		AnswerCount: g.AnswerCount(),
		Leaderboard: g.Leaderboard(),
	}
	p.Question, p.Choices, _ = g.QuestionText()
	p.Correct, _ = g.RevealedAnswer()
	return p
}

func stateName(st game.State) string {
	switch st {
	case game.QuestionOpen:
		return "question"
	case game.QuestionClosed:
		return "closed"
	case game.Finished:
		return "finished"
	}
	return "lobby"
}

// statusFor traduit une erreur métier en code HTTP.
func statusFor(err error) int {
	switch {
	case errors.Is(err, store.ErrGameNotFound):
		return http.StatusNotFound
	case errors.Is(err, game.ErrNotHost), errors.Is(err, game.ErrUnknownPlayer):
		return http.StatusForbidden
	case errors.Is(err, game.ErrInvalidPseudo), errors.Is(err, game.ErrInvalidChoice), errors.Is(err, errBadForm):
		return http.StatusBadRequest
	case errors.Is(err, game.ErrPseudoTaken), errors.Is(err, game.ErrAlreadyAnswered),
		errors.Is(err, game.ErrGameAlreadyStarted), errors.Is(err, game.ErrInvalidTransition),
		errors.Is(err, game.ErrNoPlayers), errors.Is(err, game.ErrNoOpenQuestion),
		errors.Is(err, game.ErrWrongQuestion):
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}

// fail affiche une page d'erreur lisible avec le bon code HTTP.
func (s *server) fail(w http.ResponseWriter, err error) {
	status := statusFor(err)
	msg := err.Error()
	if status == http.StatusInternalServerError {
		log.Printf("erreur interne : %v", err)
		msg = "erreur interne du serveur"
	}
	s.render(w, status, "error.html", page{Message: msg})
}

func (s *server) render(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s : %v", name, err)
	}
}

// setCookie pose un cookie secret : HttpOnly (illisible par du JavaScript), SameSite=Lax.
// shortcut: pas de Secure car le serveur tourne en HTTP ; à activer derrière HTTPS.
func setCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func cookieValue(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}
