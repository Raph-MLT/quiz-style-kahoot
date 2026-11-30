// Package web : handlers HTTP et pages HTML (aucune règle métier ici : tout passe par game).
package web

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"

	"quiz/internal/game"
	"quiz/internal/history"
	"quiz/internal/store"
)

//go:embed templates/*.html static/*
var files embed.FS

// Erreurs propres au web.
var (
	errBadForm     = errors.New("formulaire invalide")
	errBadPDF      = errors.New("envoi du cours refusé")
	errTooBig      = errors.New("fichier trop gros (20 Mo maximum)")
	errGeneration  = errors.New("la génération du quiz a échoué, réessaie avec un autre PDF ou plus tard")
	errNoGenerator = errors.New("la création de quiz à partir d'un PDF n'est pas activée sur ce serveur (pas de clé API)")
	errRateLimited = errors.New("trop de quiz générés cette heure-ci, réessaie plus tard")
	errNoHistory   = errors.New("l'historique n'est pas activé sur ce serveur")
)

// Generator fabrique n questions à partir d'un PDF (en vrai : quizgen, avec l'API Claude).
type Generator func(ctx context.Context, pdf []byte, n int) ([]game.Question, error)

// Limites de la création par PDF.
const (
	maxPDFBytes  = 20 << 20 // 20 Mo, sous la limite de l'API (32 Mo par requête)
	minGenerated = 5
	maxGenerated = 15
)

func (s *server) home(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "home.html", page{PDF: s.gen != nil})
}

// createFromPDF : l'hôte envoie un cours en PDF ; l'IA en tire n questions, puis la partie
// est créée comme avec POST /games. Tout est vérifié AVANT d'appeler l'IA (qui coûte).
func (s *server) createFromPDF(w http.ResponseWriter, r *http.Request) {
	if s.gen == nil {
		s.fail(w, errNoGenerator)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPDFBytes+1<<20) // +1 Mo pour le reste du formulaire
	pdf, n, title, err := readPDFForm(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !s.allowGeneration() {
		s.fail(w, errRateLimited)
		return
	}
	questions, err := s.gen(r.Context(), pdf, n)
	if err != nil {
		log.Printf("génération PDF : %v", err)
		s.fail(w, fmt.Errorf("%w : %v", errGeneration, err))
		return
	}
	owner := s.ensureOwner(w, r)
	quizID := ""
	if s.hist != nil {
		q, err := s.hist.SaveQuiz(owner, title, questions)
		if err != nil {
			log.Printf("historique : quiz non enregistré : %v", err) // la partie peut quand même se jouer
		}
		quizID = q.ID
	}
	s.startGame(w, r, owner, questions, quizID, title)
}

// readPDFForm lit et vérifie le fichier "pdf" et le nombre "n" du formulaire ;
// le titre du quiz est le nom du fichier sans « .pdf ».
func readPDFForm(r *http.Request) (pdf []byte, n int, title string, err error) {
	f, hdr, err := r.FormFile("pdf")
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return nil, 0, "", errTooBig
	}
	if err != nil {
		return nil, 0, "", fmt.Errorf("%w : aucun fichier reçu", errBadPDF)
	}
	defer f.Close()
	pdf, err = io.ReadAll(io.LimitReader(f, maxPDFBytes+1))
	if err != nil {
		return nil, 0, "", fmt.Errorf("%w : lecture impossible", errBadPDF)
	}
	if len(pdf) > maxPDFBytes {
		return nil, 0, "", errTooBig
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, 0, "", fmt.Errorf("%w : ce fichier n'est pas un PDF", errBadPDF)
	}
	n, err = strconv.Atoi(r.FormValue("n"))
	if err != nil || n < minGenerated || n > maxGenerated {
		return nil, 0, "", fmt.Errorf("%w : le nombre de questions doit être entre %d et %d", errBadPDF, minGenerated, maxGenerated)
	}
	return pdf, n, quizTitle(hdr.Filename), nil
}

func (s *server) createGame(w http.ResponseWriter, r *http.Request) {
	s.startGame(w, r, s.ensureOwner(w, r), s.questions, "", "Quiz par défaut")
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
		var finished *history.GameRecord
		err := s.store.With(code, func(g *game.Game) error {
			if err := action(g, token); err != nil {
				return err
			}
			if g.State() == game.Finished {
				finished = &history.GameRecord{Code: code, Leaderboard: g.Leaderboard(), Report: g.Report()}
			}
			return nil
		})
		if err != nil {
			s.fail(w, err)
			return
		}
		if finished != nil {
			s.recordGame(*finished) // hors du verrou du store : écriture sur disque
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
		p.Poll, p.Ver = "/games/"+code+"/version", g.Version()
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
		p.Poll, p.Ver = "/games/"+code+"/version?vue=joueur", g.StageVersion()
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
	err := s.store.With(r.PathValue("code"), func(g *game.Game) error {
		p = newPage(g)
		p.Poll, p.Ver = "/games/"+g.Code()+"/version?vue=joueur", g.StageVersion()
		return nil
	})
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
	PDF         bool   // accueil : création par PDF disponible
	Poll        string // adresse de version à surveiller (B2) ; "" : pas d'actualisation
	Ver         int    // version affichée sur cette page
	HasTimer    bool   // chrono en cours (B1)
	Seconds     int    // secondes restantes
	Quizzes     []quizView
	Games       []gameView
	Detail      *detailView
	Edit        []editQuestion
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
	if left, ok := g.TimeLeft(); ok {
		p.HasTimer, p.Seconds = true, int(math.Ceil(left.Seconds()))
	}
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
	case errors.Is(err, store.ErrGameNotFound), errors.Is(err, history.ErrNotFound), errors.Is(err, history.ErrBadOwner):
		return http.StatusNotFound
	case errors.Is(err, errRateLimited):
		return http.StatusTooManyRequests
	case errors.Is(err, errNoHistory):
		return http.StatusServiceUnavailable
	case errors.Is(err, game.ErrInvalidQuiz):
		return http.StatusBadRequest
	case errors.Is(err, game.ErrNotHost), errors.Is(err, game.ErrUnknownPlayer):
		return http.StatusForbidden
	case errors.Is(err, game.ErrInvalidPseudo), errors.Is(err, game.ErrInvalidChoice), errors.Is(err, errBadForm),
		errors.Is(err, errBadPDF):
		return http.StatusBadRequest
	case errors.Is(err, errTooBig):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, errGeneration):
		return http.StatusBadGateway
	case errors.Is(err, errNoGenerator):
		return http.StatusServiceUnavailable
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
