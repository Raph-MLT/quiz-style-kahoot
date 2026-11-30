package game

import "slices"

// QuestionReport : le détail d'une question en fin de partie (H3).
type QuestionReport struct {
	Text      string
	Choices   []string
	Answer    int
	Responses []Response
}

// Response : le choix d'un joueur (-1 = pas de réponse).
type Response struct {
	Pseudo string
	Choice int
}

// Version augmente à chaque changement visible : les pages se rechargent quand elle change (B2).
func (g *Game) Version() int { return g.version }

// Report renvoie le détail de chaque question, seulement une fois la partie terminée :
// avant, il révélerait les bonnes réponses (H3).
func (g *Game) Report() []QuestionReport {
	if g.state != Finished {
		return nil
	}
	report := make([]QuestionReport, len(g.questions))
	for i, q := range g.questions {
		report[i] = QuestionReport{Text: q.Text, Choices: slices.Clone(q.Choices), Answer: q.Answer}
		for _, p := range g.players {
			choice, ok := p.answers[i]
			if !ok {
				choice = -1
			}
			report[i].Responses = append(report[i].Responses, Response{Pseudo: p.pseudo, Choice: choice})
		}
	}
	return report
}

// SetQuestions remplace les questions, seulement par l'hôte et en salle d'attente (H2).
func (g *Game) SetQuestions(hostToken string, questions []Question) error {
	if !g.IsHost(hostToken) {
		return ErrNotHost
	}
	if g.state != Lobby {
		return ErrInvalidTransition
	}
	if err := ValidateQuestions(questions); err != nil {
		return err
	}
	g.questions = questions
	g.bump()
	return nil
}

// StageVersion n'augmente qu'aux étapes de la partie : c'est elle que suivent les
// pages des joueurs, pour ne pas recharger à chaque réponse d'un camarade (B2).
func (g *Game) StageVersion() int { return g.stage }

// bump note un changement d'étape (les deux compteurs augmentent).
func (g *Game) bump() {
	g.version++
	g.stage++
}

// Questions renvoie une copie des questions, bonnes réponses comprises : seulement
// à l'hôte et en salle d'attente, pour la relecture (H2).
func (g *Game) Questions(hostToken string) ([]Question, error) {
	if !g.IsHost(hostToken) {
		return nil, ErrNotHost
	}
	if g.state != Lobby {
		return nil, ErrInvalidTransition
	}
	qs := make([]Question, len(g.questions))
	for i, q := range g.questions {
		qs[i] = Question{Text: q.Text, Choices: slices.Clone(q.Choices), Answer: q.Answer}
	}
	return qs, nil
}
