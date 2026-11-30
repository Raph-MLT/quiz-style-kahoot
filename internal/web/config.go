package web

import (
	"html/template"
	"net/http"
	"sync"
	"time"

	"quiz/internal/game"
	"quiz/internal/history"
	"quiz/internal/store"
)

// Config : tout ce dont le serveur web a besoin. Seul Store est obligatoire.
type Config struct {
	Store                 *store.Store
	Questions             []game.Question // quiz par défaut
	Generator             Generator       // nil : pas de création par PDF
	History               *history.Store  // nil : pas d'historique
	MaxGenerationsPerHour int             // 0 : pas de limite
	Clock                 game.Clock      // nil : l'heure réelle
}

// NewServer renvoie le routeur HTTP du quiz.
func NewServer(c Config) http.Handler {
	if c.Clock == nil {
		c.Clock = game.RealClock{}
	}
	srv := &server{
		store:     c.Store,
		questions: c.Questions,
		gen:       c.Generator,
		hist:      c.History,
		maxGen:    c.MaxGenerationsPerHour,
		clock:     c.Clock,
		meta:      map[string]gameMeta{},
		tmpl: template.Must(template.New("").Funcs(template.FuncMap{"add1": func(i int) int { return i + 1 }}).
			ParseFS(files, "templates/*.html")),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", srv.home)
	mux.HandleFunc("POST /games", srv.createGame)
	mux.HandleFunc("POST /games/pdf", srv.createFromPDF)
	mux.HandleFunc("POST /join", srv.join)
	mux.HandleFunc("GET /host/{code}", srv.hostView)
	mux.HandleFunc("POST /host/{code}/start", srv.hostAction((*game.Game).Start))
	mux.HandleFunc("POST /host/{code}/next", srv.hostAction((*game.Game).Next))
	mux.HandleFunc("GET /host/{code}/questions", srv.editQuestions)
	mux.HandleFunc("POST /host/{code}/questions", srv.saveQuestions)
	mux.HandleFunc("GET /play/{code}", srv.playView)
	mux.HandleFunc("POST /play/{code}/answer", srv.answer)
	mux.HandleFunc("GET /games/{code}/leaderboard", srv.leaderboard)
	mux.HandleFunc("GET /games/{code}/version", srv.version)
	mux.HandleFunc("GET /historique", srv.historyList)
	mux.HandleFunc("GET /historique/parties/{id}", srv.historyGame)
	mux.HandleFunc("GET /historique/parties/{id}/csv", srv.historyCSV)
	mux.HandleFunc("POST /quizzes/{id}/play", srv.playQuiz)
	mux.Handle("GET /static/", http.FileServerFS(files))
	return mux
}

// New renvoie le routeur HTTP du quiz, sans création par PDF ni historique.
func New(s *store.Store, questions []game.Question) http.Handler {
	return NewServer(Config{Store: s, Questions: questions})
}

// NewWithGenerator : comme New, avec la création par PDF (gen == nil la désactive).
func NewWithGenerator(s *store.Store, questions []game.Question, gen Generator) http.Handler {
	return NewServer(Config{Store: s, Questions: questions, Generator: gen})
}

type server struct {
	store     *store.Store
	questions []game.Question
	gen       Generator
	hist      *history.Store
	maxGen    int
	clock     game.Clock
	tmpl      *template.Template

	mu       sync.Mutex
	genTimes []time.Time         // heures des dernières générations (limite par heure)
	meta     map[string]gameMeta // code → à qui est la partie, et de quel quiz elle vient
}

// gameMeta : ce que le web doit retenir d'une partie pour l'historique.
// shortcut: une partie abandonnée (jamais terminée) laisse sa ligne ici ; quelques
// octets par partie, à nettoyer avec store.Prune si le serveur tourne des mois.
type gameMeta struct {
	owner  string // cookie « animateur » du créateur
	quizID string // "" : quiz par défaut (pas de quiz à mettre à jour)
	title  string
}
