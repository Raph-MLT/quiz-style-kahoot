package game

import "io"

// State est l'état d'une partie. La valeur 0 veut dire « inconnu » :
// une partie mal créée ne peut donc pas être en Lobby par accident.
type State int

const (
	stateUnknown State = iota
	Lobby
)

// String rend les messages d'échec lisibles (« Lobby » au lieu de « 1 »).
func (s State) String() string {
	switch s {
	case Lobby:
		return "Lobby"
	}
	return "inconnu"
}

// Game est une partie de quiz.
type Game struct {
	code  string
	state State
}

// NewGame crée une partie en salle d'attente (R4).
func NewGame(code string) *Game {
	return &Game{code: code, state: Lobby}
}

func (g *Game) State() State { return g.state }
func (g *Game) Code() string { return g.code }

// PlayerCount : aucun joueur ne peut encore rejoindre (R5 n'existe pas encore).
func (g *Game) PlayerCount() int { return 0 }

// Join : stub, sera écrit à l'étape VERT.
func (g *Game) Join(pseudo string, src io.Reader) (string, error) { return "", nil }

// Players : stub, sera écrit à l'étape VERT.
func (g *Game) Players() []string { return nil }
