package game

import (
	"sort"
	"strings"
)

// Entry : une ligne du classement.
type Entry struct {
	Rank   int
	Pseudo string
	Score  int
}

// Rank trie par score décroissant puis par pseudo sans tenir compte de la casse (R22).
// Les ex æquo ont le même rang et le rang suivant saute : 1, 2, 2, 4 (R23).
func Rank(scores map[string]int) []Entry {
	entries := make([]Entry, 0, len(scores))
	for pseudo, score := range scores {
		entries = append(entries, Entry{Pseudo: pseudo, Score: score})
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		return strings.ToLower(a.Pseudo) < strings.ToLower(b.Pseudo)
	})
	for i := range entries {
		if i > 0 && entries[i].Score == entries[i-1].Score {
			entries[i].Rank = entries[i-1].Rank
		} else {
			entries[i].Rank = i + 1
		}
	}
	return entries
}

// Leaderboard renvoie le classement de la partie, joueurs sans réponse compris (R24).
func (g *Game) Leaderboard() []Entry { return Rank(g.Scores()) }
