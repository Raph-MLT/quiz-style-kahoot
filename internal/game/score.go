package game

// pointsCorrect : points d'une bonne réponse (R21).
const pointsCorrect = 1000

// Points : pointsCorrect pour une bonne réponse, 0 sinon (R21).
func Points(correct bool) int {
	if correct {
		return pointsCorrect
	}
	return 0
}

// Scores renvoie le score de chaque joueur (par pseudo). Une réponse ne compte
// qu'une fois sa question fermée, pour ne pas révéler la bonne réponse (R21).
func (g *Game) Scores() map[string]int {
	scores := make(map[string]int, len(g.players))
	for _, p := range g.players {
		scores[p.pseudo] = 0
		for q, choice := range p.answers {
			if g.isClosed(q) {
				scores[p.pseudo] += Points(choice == g.questions[q].Answer)
			}
		}
	}
	return scores
}

// isClosed dit si la question q est fermée (déjà passée, ou en cours mais plus ouverte).
func (g *Game) isClosed(q int) bool {
	return q < g.current || (q == g.current && g.state != QuestionOpen)
}
