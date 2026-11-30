package game

// QuestionReport : le détail d'une question en fin de partie.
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

// Stubs, seront écrits à l'étape VERT.
func (g *Game) Version() int                                       { return -1 }
func (g *Game) Report() []QuestionReport                           { return []QuestionReport{} }
func (g *Game) SetQuestions(hostToken string, qs []Question) error { return nil }
