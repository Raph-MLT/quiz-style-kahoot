package game

// State est l'état d'une partie. La valeur 0 veut dire « inconnu » :
// une partie mal créée ne peut donc pas être en Lobby par accident.
type State int

const (
	stateUnknown State = iota
	Lobby
)

// Game : stub, sera rempli à l'étape VERT.
type Game struct{}

func NewGame(code string) *Game  { return &Game{} }
func (g *Game) State() State     { return stateUnknown }
func (g *Game) Code() string     { return "" }
func (g *Game) PlayerCount() int { return -1 }
