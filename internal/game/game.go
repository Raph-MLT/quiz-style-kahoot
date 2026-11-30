package game

import (
	"encoding/hex"
	"errors"
	"io"
	"slices"
	"strings"
	"unicode/utf8"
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
	code    string
	state   State
	players []string
}

// Question : un texte, des choix, et l'index de la bonne réponse (validée en R16).
type Question struct {
	Text    string
	Choices []string
	Answer  int
}

// NewGame crée une partie en salle d'attente (R4).
func NewGame(code, hostToken string, questions []Question) *Game {
	return &Game{code: code, state: Lobby}
}

func (g *Game) State() State { return g.state }
func (g *Game) Code() string { return g.code }

func (g *Game) PlayerCount() int { return len(g.players) }

// Join valide le pseudo (R7, R8), puis ajoute le joueur et renvoie son token secret (R5, R10).
func (g *Game) Join(pseudo string, src io.Reader) (string, error) {
	pseudo = strings.TrimSpace(pseudo)
	if n := utf8.RuneCountInString(pseudo); n < minPseudoLen || n > maxPseudoLen {
		return "", ErrInvalidPseudo
	}
	for _, p := range g.players {
		if strings.EqualFold(p, pseudo) {
			return "", ErrPseudoTaken
		}
	}
	token, err := newToken(src)
	if err != nil {
		return "", err
	}
	g.players = append(g.players, pseudo)
	return token, nil
}

// tokenBytes : 16 octets = 128 bits d'aléatoire, impossible à deviner (R10).
const tokenBytes = 16

// newToken lit tokenBytes octets dans src et les renvoie en hexadécimal.
func newToken(src io.Reader) (string, error) {
	buf := make([]byte, tokenBytes)
	if _, err := io.ReadFull(src, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// Players renvoie une copie des pseudos, dans l'ordre d'arrivée.
func (g *Game) Players() []string { return slices.Clone(g.players) }

// Longueur d'un pseudo en caractères (runes), après nettoyage (R7).
// Si on les change, mettre à jour le message de ErrInvalidPseudo.
const (
	minPseudoLen = 1
	maxPseudoLen = 20
)

// ErrInvalidPseudo : pseudo vide ou trop long après nettoyage (R7).
var ErrInvalidPseudo = errors.New("pseudo invalide : 1 à 20 caractères")

// ErrPseudoTaken : un joueur a déjà ce pseudo, sans tenir compte de la casse (R8).
var ErrPseudoTaken = errors.New("pseudo déjà pris dans cette partie")

// ErrInvalidTransition : stub.
var ErrInvalidTransition = errors.New("stub")

// Start, Next, CurrentQuestion : stubs, seront écrits à l'étape VERT.
func (g *Game) Start(hostToken string) error { return nil }
func (g *Game) Next(hostToken string) error  { return nil }
func (g *Game) CurrentQuestion() int         { return -1 }
