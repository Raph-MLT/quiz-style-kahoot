package game

import (
	"reflect"
	"testing"
)

// R22 + R23 : tri par score décroissant, égalité départagée par pseudo (alphabétique, sans
// tenir compte de la casse). Les ex æquo ont le même rang, puis le rang suivant saute.
func TestRank_R22_R23(t *testing.T) {
	tests := []struct {
		name   string
		scores map[string]int
		want   []Entry
	}{
		{"R22 : score décroissant", map[string]int{"Léa": 1000, "Raph": 3000, "Zoé": 2000},
			[]Entry{{1, "Raph", 3000}, {2, "Zoé", 2000}, {3, "Léa", 1000}}},
		{"R22 : égalité → pseudo sans casse (alice avant Bob)", map[string]int{"Bob": 1000, "alice": 1000},
			[]Entry{{1, "alice", 1000}, {1, "Bob", 1000}}},
		{"R23 : exemple de la règle 3000, 2000, 2000, 1000 → 1, 2, 2, 4",
			map[string]int{"Ana": 3000, "Ben": 2000, "Cyd": 2000, "Dan": 1000},
			[]Entry{{1, "Ana", 3000}, {2, "Ben", 2000}, {2, "Cyd", 2000}, {4, "Dan", 1000}}},
		{"R23 : tous à égalité", map[string]int{"b": 0, "a": 0, "c": 0},
			[]Entry{{1, "a", 0}, {1, "b", 0}, {1, "c", 0}}},
		{"R23 : égalité en fin de classement", map[string]int{"x": 1000, "y": 0, "z": 0},
			[]Entry{{1, "x", 1000}, {2, "y", 0}, {2, "z", 0}}},
		{"un seul joueur", map[string]int{"Solo": 0}, []Entry{{1, "Solo", 0}}},
		{"aucun joueur", map[string]int{}, []Entry{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// La map n'a pas d'ordre : on répète pour vérifier que le résultat est toujours le même.
			for i := 0; i < 20; i++ {
				if got := Rank(tc.scores); !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("essai %d : Rank =\n%v\nwant\n%v", i, got, tc.want)
				}
			}
		})
	}
}

// R24 : un joueur qui n'a répondu à rien apparaît quand même, avec 0.
// Rappel twoQuestions : bonne réponse n°0 = choix 1.
func TestLeaderboard_R24(t *testing.T) {
	g, tok := newPlayingGame(t, []string{"start"}, "Raph", "Léa", "Zoé")
	_ = g.Answer(tok["Raph"], 0, 1) // bonne
	_ = g.Answer(tok["Zoé"], 0, 0)  // mauvaise ; Léa ne répond pas
	_ = g.Next(testHost)            // fermeture
	want := []Entry{{1, "Raph", 1000}, {2, "Léa", 0}, {2, "Zoé", 0}}
	if got := g.Leaderboard(); !reflect.DeepEqual(got, want) {
		t.Errorf("Leaderboard =\n%v\nwant\n%v", got, want)
	}
}
