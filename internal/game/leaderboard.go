package game

// Entry : une ligne du classement.
type Entry struct {
	Rank   int
	Pseudo string
	Score  int
}

// Rank : stub, sera écrit à l'étape VERT.
func Rank(scores map[string]int) []Entry { return nil }

// Leaderboard : stub, sera écrit à l'étape VERT.
func (g *Game) Leaderboard() []Entry { return nil }
