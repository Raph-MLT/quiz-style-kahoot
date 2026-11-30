package game

import (
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"time"
	"unicode/utf8"
)

// Erreurs métier de la partie.
var (
	ErrInvalidPseudo      = errors.New("pseudo invalide : 1 à 20 caractères")               // R7
	ErrPseudoTaken        = errors.New("pseudo déjà pris dans cette partie")                // R8
	ErrInvalidTransition  = errors.New("action impossible dans l'état actuel de la partie") // R12
	ErrNoPlayers          = errors.New("impossible de démarrer : aucun joueur")             // R13
	ErrNotHost            = errors.New("action réservée à l'hôte de la partie")             // R14
	ErrUnknownPlayer      = errors.New("joueur inconnu")                                    // R18
	ErrNoOpenQuestion     = errors.New("aucune question ouverte")                           // R18
	ErrWrongQuestion      = errors.New("ce n'est pas la question en cours")                 // R18
	ErrInvalidChoice      = errors.New("choix invalide")                                    // R18
	ErrAlreadyAnswered    = errors.New("tu as déjà répondu à cette question")               // R19
	ErrGameAlreadyStarted = errors.New("la partie a déjà commencé")                         // R9
)

// State est l'état d'une partie. La valeur 0 veut dire « inconnu » :
// une partie mal créée ne peut donc pas être en Lobby par accident.
type State int

const (
	stateUnknown State = iota
	Lobby
	QuestionOpen
	QuestionClosed
	Finished
)

// String rend les messages d'échec lisibles (« Lobby » au lieu de « 1 »).
func (s State) String() string {
	switch s {
	case Lobby:
		return "Lobby"
	case QuestionOpen:
		return "Question"
	case QuestionClosed:
		return "QuestionClosed"
	case Finished:
		return "Finished"
	}
	return "inconnu"
}

// Game est une partie de quiz.
type Game struct {
	code      string
	hostToken string
	questions []Question
	state     State
	current   int // index de la question en cours
	players   []*player
	version   int           // augmente à chaque changement visible (B2)
	stage     int           // augmente seulement aux étapes : arrivée, démarrage, suivante, fermeture
	clock     Clock         // nil : pas de chrono
	duration  time.Duration // durée d'une question (B1)
	openedAt  time.Time     // ouverture de la question en cours
}

// player : un joueur et son token secret.
type player struct {
	pseudo  string
	token   string
	answers map[int]int // n° de question → n° du choix
	points  map[int]int // n° de question → points gagnés
}

// Question : un texte, des choix, et l'index de la bonne réponse (validée en R16).
type Question struct {
	Text    string
	Choices []string
	Answer  int
}

// NewGame crée une partie en salle d'attente (R4).
func NewGame(code, hostToken string, questions []Question, opts ...Option) *Game {
	g := &Game{code: code, hostToken: hostToken, questions: questions, state: Lobby}
	for _, opt := range opts {
		opt(g)
	}
	return g
}

func (g *Game) State() State { return g.state }
func (g *Game) Code() string { return g.code }

func (g *Game) PlayerCount() int { return len(g.players) }

// Join vérifie l'état (R9), valide le pseudo (R7, R8), puis ajoute le joueur et renvoie son token secret (R5, R10).
func (g *Game) Join(pseudo string, src io.Reader) (string, error) {
	if g.state != Lobby {
		return "", ErrGameAlreadyStarted
	}
	pseudo = strings.TrimSpace(pseudo)
	if n := utf8.RuneCountInString(pseudo); n < minPseudoLen || n > maxPseudoLen {
		return "", ErrInvalidPseudo
	}
	for _, p := range g.players {
		if strings.EqualFold(p.pseudo, pseudo) {
			return "", ErrPseudoTaken
		}
	}
	token, err := NewToken(src)
	if err != nil {
		return "", err
	}
	g.players = append(g.players, &player{pseudo: pseudo, token: token, answers: map[int]int{}, points: map[int]int{}})
	g.bump()
	return token, nil
}

// tokenBytes : 16 octets = 128 bits d'aléatoire, impossible à deviner (R10).
const tokenBytes = 16

// NewToken lit tokenBytes octets dans src et les renvoie en hexadécimal.
func NewToken(src io.Reader) (string, error) {
	buf := make([]byte, tokenBytes)
	if _, err := io.ReadFull(src, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// Players renvoie une copie des pseudos, dans l'ordre d'arrivée.
func (g *Game) Players() []string {
	pseudos := make([]string, len(g.players))
	for i, p := range g.players {
		pseudos[i] = p.pseudo
	}
	return pseudos
}

// Longueur d'un pseudo en caractères (runes), après nettoyage (R7).
// Si on les change, mettre à jour le message de ErrInvalidPseudo (en haut du fichier).
const (
	minPseudoLen = 1
	maxPseudoLen = 20
)

// Start ouvre la première question (R12), s'il y a au moins un joueur (R13).
func (g *Game) Start(hostToken string) error {
	if !g.IsHost(hostToken) {
		return ErrNotHost
	}
	if g.state != Lobby {
		return ErrInvalidTransition
	}
	if len(g.players) == 0 {
		return ErrNoPlayers
	}
	g.state = QuestionOpen
	g.current = 0
	g.open()
	g.bump()
	return nil
}

// Next ferme la question ouverte, ou passe à la suivante,
// ou termine la partie après la dernière (R12, R15).
func (g *Game) Next(hostToken string) error {
	if !g.IsHost(hostToken) {
		return ErrNotHost
	}
	switch g.state {
	case QuestionOpen:
		g.state = QuestionClosed
	case QuestionClosed:
		if g.current == len(g.questions)-1 {
			g.state = Finished
		} else {
			g.current++
			g.state = QuestionOpen
			g.open()
		}
	default:
		return ErrInvalidTransition
	}
	g.bump()
	return nil
}

// open note l'heure d'ouverture de la question en cours (chrono B1).
func (g *Game) open() {
	if g.clock != nil {
		g.openedAt = g.clock.Now()
	}
}

// IsHost dit si token est le token hôte (R14).
func (g *Game) IsHost(token string) bool {
	return sameToken(token, g.hostToken)
}

// sameToken compare deux tokens en temps constant (subtle.ConstantTimeCompare) : on ne peut
// pas deviner un token en mesurant la durée de la comparaison. Un token vide n'est jamais valide.
func sameToken(given, expected string) bool {
	return expected != "" && subtle.ConstantTimeCompare([]byte(given), []byte(expected)) == 1
}

// CurrentQuestion renvoie l'index de la question en cours.
func (g *Game) CurrentQuestion() int { return g.current }

// Answer enregistre le choix d'un joueur pour la question en cours, une seule fois (R17, R18, R19).
func (g *Game) Answer(playerToken string, question, choice int) error {
	p := g.playerByToken(playerToken)
	if p == nil {
		return ErrUnknownPlayer
	}
	if g.state != QuestionOpen {
		return ErrNoOpenQuestion
	}
	if g.expired() {
		g.Tick() // la question se ferme : le serveur fait foi (B1)
		return ErrTimeUp
	}
	if question != g.current {
		return ErrWrongQuestion
	}
	if choice < 0 || choice >= len(g.questions[g.current].Choices) {
		return ErrInvalidChoice
	}
	if _, done := p.answers[question]; done {
		return ErrAlreadyAnswered
	}
	p.answers[question] = choice
	p.points[question] = g.points(choice == g.questions[question].Answer)
	if g.AnswerCount() == len(g.players) {
		g.state = QuestionClosed // R20 : tout le monde a répondu
		g.stage++
	}
	g.version++ // une simple réponse ne change que la page hôte (compteur)
	return nil
}

// playerByToken renvoie le joueur qui a ce token, ou nil.
func (g *Game) playerByToken(token string) *player {
	for _, p := range g.players {
		if sameToken(token, p.token) {
			return p
		}
	}
	return nil
}

// AnswerCount renvoie le nombre de joueurs qui ont répondu à la question en cours.
func (g *Game) AnswerCount() int {
	n := 0
	for _, p := range g.players {
		if _, ok := p.answers[g.current]; ok {
			n++
		}
	}
	return n
}

// AnswerOf renvoie le choix du joueur pour la question en cours, s'il a répondu.
func (g *Game) AnswerOf(playerToken string) (int, bool) {
	p := g.playerByToken(playerToken)
	if p == nil {
		return 0, false
	}
	c, ok := p.answers[g.current]
	return c, ok
}
