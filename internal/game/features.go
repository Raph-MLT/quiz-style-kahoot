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
	g.version++
	return nil
}

// Stubs, seront écrits à l'étape VERT.
func (g *Game) StageVersion() int                              { return -1 }
func (g *Game) Questions(hostToken string) ([]Question, error) { return nil, nil }
