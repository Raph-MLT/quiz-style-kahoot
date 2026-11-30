package game

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Données de test communes.
const testHost = "host-token"

var (
	oneQuestion = []Question{
		{Text: "2 + 2 ?", Choices: []string{"3", "4"}, Answer: 1},
	}
	twoQuestions = []Question{
		{Text: "2 + 2 ?", Choices: []string{"3", "4"}, Answer: 1},
		{Text: "Capitale de la France ?", Choices: []string{"Paris", "Lyon", "Nice"}, Answer: 0},
	}
)

// newGameWith crée une partie en Lobby où les pseudos donnés ont déjà rejoint.
func newGameWith(t *testing.T, pseudos ...string) *Game {
	t.Helper()
	g := NewGame("AB3X9K", testHost, twoQuestions)
	for _, p := range pseudos {
		if _, err := g.Join(p, rand.Reader); err != nil {
			t.Fatalf("Join(%q) : erreur inattendue %v", p, err)
		}
	}
	return g
}

// act joue l'action "start" ou "next" avec le token donné.
func act(g *Game, action, token string) error {
	if action == "start" {
		return g.Start(token)
	}
	return g.Next(token)
}

// R4 : une nouvelle partie est dans l'état Lobby, garde son code et n'a aucun joueur.
func TestNewGame_R4(t *testing.T) {
	g := NewGame("AB3X9K", testHost, twoQuestions)

	if got, want := g.State(), Lobby; got != want {
		t.Errorf("State() = %v, want %v", got, want)
	}
	if got, want := g.Code(), "AB3X9K"; got != want {
		t.Errorf("Code() = %q, want %q", got, want)
	}
	if got, want := g.PlayerCount(), 0; got != want {
		t.Errorf("PlayerCount() = %d, want %d", got, want)
	}
}

// R5 : on rejoint une partie avec un pseudo ; les joueurs sont gardés dans l'ordre d'arrivée.
func TestJoin_R5(t *testing.T) {
	tests := []struct {
		name    string
		pseudos []string
		want    []string
	}{
		{"un joueur", []string{"Raph"}, []string{"Raph"}},
		{"deux joueurs, ordre d'arrivée", []string{"Raph", "Léa"}, []string{"Raph", "Léa"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGame("AB3X9K", testHost, twoQuestions)
			for _, p := range tc.pseudos {
				if _, err := g.Join(p, rand.Reader); err != nil {
					t.Fatalf("Join(%q) : erreur inattendue %v", p, err)
				}
			}
			if got, want := g.PlayerCount(), len(tc.want); got != want {
				t.Errorf("PlayerCount() = %d, want %d", got, want)
			}
			if got := g.Players(); !slices.Equal(got, tc.want) {
				t.Errorf("Players() = %q, want %q", got, tc.want)
			}
		})
	}
}

// R5 : rejoindre la partie A ne change pas la partie B.
func TestJoin_R5_GamesAreIndependent(t *testing.T) {
	a, b := NewGame("AAAAAA", testHost, twoQuestions), NewGame("BBBBBB", testHost, twoQuestions)
	if _, err := a.Join("Raph", rand.Reader); err != nil {
		t.Fatalf("Join : erreur inattendue %v", err)
	}
	if got, want := b.PlayerCount(), 0; got != want {
		t.Errorf("B.PlayerCount() = %d, want %d", got, want)
	}
	if got, want := a.PlayerCount(), 1; got != want {
		t.Errorf("A.PlayerCount() = %d, want %d", got, want)
	}
}

// R5 (protection) : modifier la liste reçue de Players() ne doit pas modifier la partie.
func TestPlayers_R5_ReturnsCopy(t *testing.T) {
	g := NewGame("AB3X9K", testHost, twoQuestions)
	if _, err := g.Join("Raph", rand.Reader); err != nil {
		t.Fatalf("Join : erreur inattendue %v", err)
	}
	p := g.Players()
	p[0] = "Pirate"
	if got, want := g.Players(), []string{"Raph"}; !slices.Equal(got, want) {
		t.Errorf("Players() = %q, want %q", got, want)
	}
}

// R7 : pseudo nettoyé (espaces autour retirés), puis 1 à 20 caractères, sinon ErrInvalidPseudo.
// Chaque cas part d'une partie qui contient déjà "Zoé" : après un refus, elle doit rester seule.
func TestJoin_R7_PseudoValidation(t *testing.T) {
	letters20 := "abcdefghijklmnopqrst" // 20 lettres comptées à la main
	tests := []struct {
		name        string
		pseudo      string
		wantErr     error
		wantPlayers []string
	}{
		{"normal", "Raph", nil, []string{"Zoé", "Raph"}},
		{"espaces autour retirés", "  Raph  ", nil, []string{"Zoé", "Raph"}},
		{"espace au milieu gardé", "Raph M", nil, []string{"Zoé", "Raph M"}},
		{"1 caractère (minimum)", "A", nil, []string{"Zoé", "A"}},
		{"20 caractères (maximum)", letters20, nil, []string{"Zoé", letters20}},
		{"21 caractères (maximum + 1)", letters20 + "u", ErrInvalidPseudo, []string{"Zoé"}},
		{"20 caractères + espaces autour", "  " + letters20 + "  ", nil, []string{"Zoé", letters20}},
		{"20 é (20 caractères, 40 octets)", strings.Repeat("é", 20), nil, []string{"Zoé", strings.Repeat("é", 20)}},
		{"21 é", strings.Repeat("é", 21), ErrInvalidPseudo, []string{"Zoé"}},
		{"vide", "", ErrInvalidPseudo, []string{"Zoé"}},
		{"espaces seuls", "   ", ErrInvalidPseudo, []string{"Zoé"}},
		{"tabulation et retour à la ligne seuls", "\t\n", ErrInvalidPseudo, []string{"Zoé"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newGameWith(t, "Zoé")
			_, err := g.Join(tc.pseudo, rand.Reader)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Join(%q) err = %v, want %v", tc.pseudo, err, tc.wantErr)
			}
			if got := g.Players(); !slices.Equal(got, tc.wantPlayers) {
				t.Errorf("Players() = %q, want %q", got, tc.wantPlayers)
			}
		})
	}
}

// R8 : pseudo unique dans la partie, sans tenir compte de la casse, sinon ErrPseudoTaken.
func TestJoin_R8_PseudoTaken(t *testing.T) {
	tests := []struct {
		name        string
		existing    []string
		pseudo      string
		wantErr     error
		wantPlayers []string
	}{
		{"identique", []string{"Raph"}, "Raph", ErrPseudoTaken, []string{"Raph"}},
		{"minuscules", []string{"Raph"}, "raph", ErrPseudoTaken, []string{"Raph"}},
		{"majuscules", []string{"Raph"}, "RAPH", ErrPseudoTaken, []string{"Raph"}},
		{"nettoyé avant comparaison", []string{"Raph"}, "  raph  ", ErrPseudoTaken, []string{"Raph"}},
		{"accent en majuscule", []string{"Zoé"}, "ZOÉ", ErrPseudoTaken, []string{"Zoé"}},
		{"doublon pas en 1re position", []string{"Léa", "Raph"}, "raph", ErrPseudoTaken, []string{"Léa", "Raph"}},
		{"pseudo différent", []string{"Raph"}, "Raph2", nil, []string{"Raph", "Raph2"}},
		{"espace au milieu = différent", []string{"Raph"}, "Raph M", nil, []string{"Raph", "Raph M"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newGameWith(t, tc.existing...)
			_, err := g.Join(tc.pseudo, rand.Reader)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Join(%q) err = %v, want %v", tc.pseudo, err, tc.wantErr)
			}
			if got := g.Players(); !slices.Equal(got, tc.wantPlayers) {
				t.Errorf("Players() = %q, want %q", got, tc.wantPlayers)
			}
		})
	}
}

// R10 : chaque joueur reçoit un token secret : 16 octets de la source, en hexadécimal (32 caractères).
func TestJoin_R10_TokenFromSource(t *testing.T) {
	g := NewGame("AB3X9K", testHost, twoQuestions)
	src := bytes.NewReader([]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f})
	got, err := g.Join("Raph", src)
	if err != nil {
		t.Fatalf("Join : erreur inattendue %v", err)
	}
	if want := "000102030405060708090a0b0c0d0e0f"; got != want {
		t.Errorf("token = %q, want %q", got, want)
	}
}

// R10 : avec crypto/rand, deux joueurs ont deux tokens différents de 32 caractères hexadécimaux.
func TestJoin_R10_TokensAreDistinct(t *testing.T) {
	hex32 := regexp.MustCompile(`^[0-9a-f]{32}$`)
	g := NewGame("AB3X9K", testHost, twoQuestions)
	t1, err1 := g.Join("Raph", rand.Reader)
	t2, err2 := g.Join("Léa", rand.Reader)
	if err1 != nil || err2 != nil {
		t.Fatalf("Join : erreurs inattendues %v, %v", err1, err2)
	}
	for _, tok := range []string{t1, t2} {
		if !hex32.MatchString(tok) {
			t.Errorf("token %q, want 32 caractères hexadécimaux", tok)
		}
	}
	if t1 == t2 {
		t.Errorf("les deux tokens sont identiques : %q", t1)
	}
}

// R10 : si la source tombe en panne, on renvoie son erreur et le joueur n'est pas ajouté.
func TestJoin_R10_SourceFails(t *testing.T) {
	g := newGameWith(t, "Zoé")
	tok, err := g.Join("Raph", errReader{})
	if !errors.Is(err, errBoom) {
		t.Errorf("err = %v, want errBoom", err)
	}
	if tok != "" {
		t.Errorf("token = %q, want \"\"", tok)
	}
	if got, want := g.Players(), []string{"Zoé"}; !slices.Equal(got, want) {
		t.Errorf("Players() = %q, want %q", got, want)
	}
}

// R10 : un pseudo refusé ne consomme pas la source : l'erreur de validation passe avant
// (la source est en panne ; si elle était lue, on obtiendrait errBoom).
func TestJoin_R10_ValidationBeforeToken(t *testing.T) {
	tests := []struct {
		name    string
		pseudo  string
		wantErr error
	}{
		{"pseudo vide", "", ErrInvalidPseudo},
		{"pseudo déjà pris", "zoé", ErrPseudoTaken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newGameWith(t, "Zoé")
			tok, err := g.Join(tc.pseudo, errReader{})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
			if tok != "" {
				t.Errorf("token = %q, want \"\"", tok)
			}
		})
	}
}

// R12 + R15 : Lobby → Question → QuestionClosed → … → Finished.
// Toute autre transition renvoie ErrInvalidTransition et ne change rien.
// La partie a 1 joueur et le bon token hôte. "setup" est joué d'abord (doit réussir),
// puis "action" est testée. wantIndex = -1 : pas de question en cours à vérifier (Finished).
func TestTransitions_R12_R15(t *testing.T) {
	tests := []struct {
		name      string
		questions []Question
		setup     []string
		action    string
		wantErr   error
		wantState State
		wantIndex int
	}{
		{"Lobby → Start → Question n°0", twoQuestions, nil, "start", nil, QuestionOpen, 0},
		{"Question n°0 → Next → fermée", twoQuestions, []string{"start"}, "next", nil, QuestionClosed, 0},
		{"fermée n°0 → Next → Question n°1", twoQuestions, []string{"start", "next"}, "next", nil, QuestionOpen, 1},
		{"Question n°1 (dernière) → Next → fermée", twoQuestions, []string{"start", "next", "next"}, "next", nil, QuestionClosed, 1},
		{"R15 : dernière fermée → Next → Finished", twoQuestions, []string{"start", "next", "next", "next"}, "next", nil, Finished, -1},
		{"R15 : partie à 1 question → Finished", oneQuestion, []string{"start", "next"}, "next", nil, Finished, -1},
		{"Start pendant une question", twoQuestions, []string{"start"}, "start", ErrInvalidTransition, QuestionOpen, 0},
		{"Start sur question fermée", twoQuestions, []string{"start", "next"}, "start", ErrInvalidTransition, QuestionClosed, 0},
		{"Start sur partie terminée", oneQuestion, []string{"start", "next", "next"}, "start", ErrInvalidTransition, Finished, -1},
		{"Next en Lobby", twoQuestions, nil, "next", ErrInvalidTransition, Lobby, -1},
		{"Next sur partie terminée", oneQuestion, []string{"start", "next", "next"}, "next", ErrInvalidTransition, Finished, -1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGame("AB3X9K", testHost, tc.questions)
			if _, err := g.Join("Raph", rand.Reader); err != nil {
				t.Fatalf("Join : erreur inattendue %v", err)
			}
			for i, a := range tc.setup {
				if err := act(g, a, testHost); err != nil {
					t.Fatalf("setup[%d] %s : erreur inattendue %v", i, a, err)
				}
			}
			err := act(g, tc.action, testHost)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("%s : err = %v, want %v", tc.action, err, tc.wantErr)
			}
			if got := g.State(); got != tc.wantState {
				t.Errorf("State() = %v, want %v", got, tc.wantState)
			}
			if tc.wantIndex >= 0 {
				if got := g.CurrentQuestion(); got != tc.wantIndex {
					t.Errorf("CurrentQuestion() = %d, want %d", got, tc.wantIndex)
				}
			}
		})
	}
}

// R13 : démarrer une partie sans joueur → ErrNoPlayers, et la partie reste en Lobby.
func TestStart_R13_NoPlayers(t *testing.T) {
	t.Run("0 joueur : refusé, reste en Lobby", func(t *testing.T) {
		g := NewGame("AB3X9K", testHost, twoQuestions)
		if err := g.Start(testHost); !errors.Is(err, ErrNoPlayers) {
			t.Errorf("Start err = %v, want %v", err, ErrNoPlayers)
		}
		if got, want := g.State(), Lobby; got != want {
			t.Errorf("State() = %v, want %v", got, want)
		}
	})
	t.Run("refus puis 1 joueur rejoint : Start réussit", func(t *testing.T) {
		g := NewGame("AB3X9K", testHost, twoQuestions)
		_ = g.Start(testHost) // refusé : 0 joueur (vérifié dans le cas précédent)
		if _, err := g.Join("Raph", rand.Reader); err != nil {
			t.Fatalf("Join après refus : erreur inattendue %v", err)
		}
		if err := g.Start(testHost); err != nil {
			t.Errorf("Start err = %v, want nil", err)
		}
		if got, want := g.State(), QuestionOpen; got != want {
			t.Errorf("State() = %v, want %v", got, want)
		}
	})
	t.Run("1 joueur (limite) : Start réussit", func(t *testing.T) {
		g := newGameWith(t, "Raph")
		if err := g.Start(testHost); err != nil {
			t.Errorf("Start err = %v, want nil", err)
		}
		if got, want := g.State(), QuestionOpen; got != want {
			t.Errorf("State() = %v, want %v", got, want)
		}
	})
}

// R14 : seul l'hôte (bon token) peut démarrer et passer à la suite ; sinon ErrNotHost,
// et ni l'état ni la question en cours ne changent.
// Le token "<joueur>" est remplacé par le vrai token du joueur Raph.
func TestHostOnly_R14(t *testing.T) {
	tests := []struct {
		name      string
		gameHost  string   // token hôte donné à NewGame
		setup     []string // actions faites avec le bon token, avant le test
		action    string
		token     string
		wantState State
		wantIndex int // -1 : pas vérifié (Lobby, Finished)
	}{
		{"Start, token vide", testHost, nil, "start", "", Lobby, -1},
		{"Start, faux token", testHost, nil, "start", "pirate", Lobby, -1},
		{"Start, token d'un joueur", testHost, nil, "start", "<joueur>", Lobby, -1},
		{"Start, bon token en majuscules", testHost, nil, "start", "HOST-TOKEN", Lobby, -1},
		{"Next, faux token, question ouverte", testHost, []string{"start"}, "next", "pirate", QuestionOpen, 0},
		{"Next, faux token, question fermée", testHost, []string{"start", "next"}, "next", "pirate", QuestionClosed, 0},
		{"Next, faux token, partie terminée (token vérifié avant l'état)", testHost,
			[]string{"start", "next", "next", "next", "next"}, "next", "pirate", Finished, -1},
		{"partie avec token hôte vide : Start(\"\") refusé", "", nil, "start", "", Lobby, -1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGame("AB3X9K", tc.gameHost, twoQuestions)
			playerTok, err := g.Join("Raph", rand.Reader)
			if err != nil {
				t.Fatalf("Join : erreur inattendue %v", err)
			}
			for i, a := range tc.setup {
				if err := act(g, a, testHost); err != nil {
					t.Fatalf("setup[%d] %s : erreur inattendue %v", i, a, err)
				}
			}
			tok := tc.token
			if tok == "<joueur>" {
				tok = playerTok
			}
			err = act(g, tc.action, tok)
			if !errors.Is(err, ErrNotHost) {
				t.Errorf("%s(%q) err = %v, want %v", tc.action, tok, err, ErrNotHost)
			}
			if got := g.State(); got != tc.wantState {
				t.Errorf("State() = %v, want %v", got, tc.wantState)
			}
			if tc.wantIndex >= 0 {
				if got := g.CurrentQuestion(); got != tc.wantIndex {
					t.Errorf("CurrentQuestion() = %d, want %d", got, tc.wantIndex)
				}
			}
		})
	}
}

// R9 : on ne rejoint qu'en Lobby, sinon ErrGameAlreadyStarted (vérifié avant le pseudo et
// avant la source aléatoire). La liste des joueurs ne change pas.
func TestJoin_R9_OnlyInLobby(t *testing.T) {
	tests := []struct {
		name        string
		setup       []string
		pseudo      string
		src         io.Reader
		wantErr     error
		wantPlayers []string
	}{
		{"partie en Question", []string{"start"}, "Léa", rand.Reader, ErrGameAlreadyStarted, []string{"Raph"}},
		{"question fermée", []string{"start", "next"}, "Léa", rand.Reader, ErrGameAlreadyStarted, []string{"Raph"}},
		{"partie terminée", []string{"start", "next", "next", "next", "next"}, "Léa", rand.Reader, ErrGameAlreadyStarted, []string{"Raph"}},
		{"pseudo invalide en Question : l'état passe avant", []string{"start"}, "", rand.Reader, ErrGameAlreadyStarted, []string{"Raph"}},
		{"source en panne en Question : non lue", []string{"start"}, "Léa", errReader{}, ErrGameAlreadyStarted, []string{"Raph"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := newGameWith(t, "Raph")
			for i, a := range tc.setup {
				if err := act(g, a, testHost); err != nil {
					t.Fatalf("setup[%d] %s : erreur inattendue %v", i, a, err)
				}
			}
			tok, err := g.Join(tc.pseudo, tc.src)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Join err = %v, want %v", err, tc.wantErr)
			}
			if tok != "" {
				t.Errorf("token = %q, want \"\"", tok)
			}
			if got := g.Players(); !slices.Equal(got, tc.wantPlayers) {
				t.Errorf("Players() = %q, want %q", got, tc.wantPlayers)
			}
		})
	}
	t.Run("Lobby après un Start refusé : on peut rejoindre", func(t *testing.T) {
		g := newGameWith(t, "Raph")
		_ = g.Start("pirate") // refusé (R14)
		if _, err := g.Join("Léa", rand.Reader); err != nil {
			t.Errorf("Join err = %v, want nil", err)
		}
		if got, want := g.Players(), []string{"Raph", "Léa"}; !slices.Equal(got, want) {
			t.Errorf("Players() = %q, want %q", got, want)
		}
	})
}
