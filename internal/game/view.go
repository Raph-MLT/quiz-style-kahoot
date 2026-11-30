package game

// Stubs, seront écrits à l'étape VERT.
func (g *Game) RevealedAnswer() (int, bool)                { return 0, true }
func (g *Game) QuestionText() (string, []string, bool)     { return "", nil, true }
func (g *Game) QuestionCount() int                         { return -1 }
func (g *Game) PseudoOf(playerToken string) (string, bool) { return "", true }
