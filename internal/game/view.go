package game

import "slices"

// RevealedAnswer renvoie la bonne réponse de la question en cours, SEULEMENT si elle est
// fermée : avant, elle ne doit jamais sortir de la partie.
func (g *Game) RevealedAnswer() (int, bool) {
	if g.state != QuestionClosed {
		return 0, false
	}
	return g.questions[g.current].Answer, true
}

// QuestionText renvoie le texte et une copie des choix de la question en cours
// (en Question ou QuestionClosed). Jamais la bonne réponse.
func (g *Game) QuestionText() (string, []string, bool) {
	if g.state != QuestionOpen && g.state != QuestionClosed {
		return "", nil, false
	}
	q := g.questions[g.current]
	return q.Text, slices.Clone(q.Choices), true
}

// QuestionCount renvoie le nombre de questions de la partie.
func (g *Game) QuestionCount() int { return len(g.questions) }

// PseudoOf renvoie le pseudo du joueur qui a ce token.
func (g *Game) PseudoOf(playerToken string) (string, bool) {
	p := g.playerByToken(playerToken)
	if p == nil {
		return "", false
	}
	return p.pseudo, true
}
