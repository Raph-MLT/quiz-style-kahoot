package web

import (
	"crypto/rand"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"quiz/internal/game"
	"quiz/internal/store"
)

var questions = []game.Question{
	{Text: "Combien font 2 + 2 ?", Choices: []string{"Trois", "Quatre"}, Answer: 1},
	{Text: "Capitale de la France ?", Choices: []string{"Paris", "Lyon"}, Answer: 0},
}

// send envoie une requête (formulaire si form != nil) avec les cookies donnés.
func send(h http.Handler, method, path string, form url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

// cookieNamed renvoie le cookie posé par la réponse, ou nil.
func cookieNamed(rr *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rr.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// setup crée un serveur, une partie, et fait rejoindre les pseudos donnés.
// Renvoie le serveur, le store, le code, le cookie hôte et les cookies joueurs.
func setup(t *testing.T, pseudos ...string) (http.Handler, *store.Store, string, *http.Cookie, map[string]*http.Cookie) {
	t.Helper()
	s := store.New(rand.Reader)
	h := New(s, questions)
	rr := send(h, "POST", "/games", url.Values{})
	code := strings.TrimPrefix(rr.Header().Get("Location"), "/host/")
	host := cookieNamed(rr, "host_"+code)
	if host == nil {
		t.Fatalf("pas de cookie hôte (status %d)", rr.Code)
	}
	players := map[string]*http.Cookie{}
	for _, p := range pseudos {
		rr := send(h, "POST", "/join", url.Values{"code": {code}, "pseudo": {p}})
		c := cookieNamed(rr, "player_"+code)
		if rr.Code != http.StatusSeeOther || c == nil {
			t.Fatalf("join %q : status %d, cookie %v", p, rr.Code, c)
		}
		players[p] = c
	}
	return h, s, code, host, players
}

func stateOf(t *testing.T, s *store.Store, code string) game.State {
	t.Helper()
	var st game.State
	if err := s.With(code, func(g *game.Game) error { st = g.State(); return nil }); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestHome(t *testing.T) {
	h := New(store.New(rand.Reader), questions)
	rr := send(h, "GET", "/", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	for _, want := range []string{`action="/games"`, `action="/join"`, `name="pseudo"`, `name="code"`} {
		if !strings.Contains(rr.Body.String(), want) {
			t.Errorf("page d'accueil sans %s", want)
		}
	}
}

// R1 + R3 + R4 : POST /games crée une partie, pose le cookie hôte (HttpOnly), redirige vers /host/{code}.
func TestCreateGame_R1_R3_R4(t *testing.T) {
	s := store.New(rand.Reader)
	h := New(s, questions)
	rr := send(h, "POST", "/games", url.Values{})
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", rr.Code)
	}
	loc := rr.Header().Get("Location")
	if !regexp.MustCompile(`^/host/[2-9A-HJKMNP-Z]{6}$`).MatchString(loc) {
		t.Fatalf("Location = %q, want /host/<code R1>", loc)
	}
	code := strings.TrimPrefix(loc, "/host/")
	c := cookieNamed(rr, "host_"+code)
	if c == nil || !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(c.Value) || !c.HttpOnly {
		t.Fatalf("cookie hôte = %+v, want 32 hex HttpOnly", c)
	}
	if got := stateOf(t, s, code); got != game.Lobby {
		t.Errorf("State() = %v, want Lobby", got)
	}
	page := send(h, "GET", loc, nil, c)
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), code) {
		t.Errorf("GET %s : status %d, code affiché = %v", loc, page.Code, strings.Contains(page.Body.String(), code))
	}
}

// R5 à R9 via HTTP : codes de statut cohérents + page HTML lisible.
func TestJoin_HTTP(t *testing.T) {
	h, _, code, host, _ := setup(t, "Raph")
	tests := []struct {
		name, code, pseudo string
		wantStatus         int
		wantText           string
	}{
		{"R5 : code inconnu", "ZZZZZZ", "Léa", http.StatusNotFound, "introuvable"},
		{"R7 : pseudo vide", code, "  ", http.StatusBadRequest, "pseudo invalide"},
		{"R7 : pseudo de 21 caractères", code, strings.Repeat("a", 21), http.StatusBadRequest, "pseudo invalide"},
		{"R8 : pseudo pris (casse)", code, "RAPH", http.StatusConflict, "déjà pris"},
		{"R5 + R6 : ok, code en minuscules avec espaces", " " + strings.ToLower(code) + " ", "Léa", http.StatusSeeOther, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rr := send(h, "POST", "/join", url.Values{"code": {tc.code}, "pseudo": {tc.pseudo}})
			if rr.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rr.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusSeeOther {
				if loc := rr.Header().Get("Location"); loc != "/play/"+code {
					t.Errorf("Location = %q, want /play/%s", loc, code)
				}
				if c := cookieNamed(rr, "player_"+code); c == nil || !c.HttpOnly || len(c.Value) != 32 {
					t.Errorf("cookie joueur = %+v, want 32 caractères HttpOnly", c)
				}
				return
			}
			if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
				t.Errorf("Content-Type = %q, want text/html", ct)
			}
			if !strings.Contains(rr.Body.String(), tc.wantText) {
				t.Errorf("page d'erreur sans %q", tc.wantText)
			}
			if c := cookieNamed(rr, "player_"+code); c != nil {
				t.Errorf("cookie joueur posé malgré l'erreur")
			}
		})
	}
	t.Run("R9 : partie démarrée", func(t *testing.T) {
		if rr := send(h, "POST", "/host/"+code+"/start", url.Values{}, host); rr.Code != http.StatusSeeOther {
			t.Fatalf("start : status %d", rr.Code)
		}
		rr := send(h, "POST", "/join", url.Values{"code": {code}, "pseudo": {"Tard"}})
		if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "déjà commencé") {
			t.Errorf("status = %d, want 409 avec « déjà commencé »", rr.Code)
		}
	})
}

// R14 : un joueur (ou personne) ne peut pas utiliser les routes hôte.
func TestHostRoutes_R14(t *testing.T) {
	h, s, code, host, players := setup(t, "Raph")
	fakeHost := &http.Cookie{Name: "host_" + code, Value: players["Raph"].Value} // token joueur dans le cookie hôte
	tests := []struct {
		name, method, path string
		cookies            []*http.Cookie
		wantStatus         int
	}{
		{"vue hôte sans cookie", "GET", "/host/" + code, nil, http.StatusForbidden},
		{"vue hôte avec cookie joueur", "GET", "/host/" + code, []*http.Cookie{players["Raph"]}, http.StatusForbidden},
		{"start avec token joueur", "POST", "/host/" + code + "/start", []*http.Cookie{fakeHost}, http.StatusForbidden},
		{"next sans cookie", "POST", "/host/" + code + "/next", nil, http.StatusForbidden},
		{"vue hôte, partie inconnue", "GET", "/host/ZZZZZZ", []*http.Cookie{host}, http.StatusNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var form url.Values
			if tc.method == "POST" {
				form = url.Values{}
			}
			if rr := send(h, tc.method, tc.path, form, tc.cookies...); rr.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rr.Code, tc.wantStatus)
			}
		})
	}
	if got := stateOf(t, s, code); got != game.Lobby {
		t.Errorf("après les refus, State() = %v, want Lobby", got)
	}
	rr := send(h, "POST", "/host/"+code+"/start", url.Values{}, host)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/host/"+code {
		t.Errorf("start hôte : status %d, Location %q", rr.Code, rr.Header().Get("Location"))
	}
	if got := stateOf(t, s, code); got != game.QuestionOpen {
		t.Errorf("après start, State() = %v, want Question", got)
	}
}

// R13 : démarrer sans joueur → 409.
func TestStart_R13_HTTP(t *testing.T) {
	h, _, code, host, _ := setup(t)
	if rr := send(h, "POST", "/host/"+code+"/start", url.Values{}, host); rr.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rr.Code)
	}
}

// Sécurité : la bonne réponse n'apparaît dans AUCUNE page avant la fermeture de la question.
func TestAnswerHiddenUntilClosed(t *testing.T) {
	h, _, code, host, players := setup(t, "Raph", "Léa")
	send(h, "POST", "/host/"+code+"/start", url.Values{}, host)
	pages := map[string]*httptest.ResponseRecorder{
		"joueur":     send(h, "GET", "/play/"+code, nil, players["Raph"]),
		"hôte":       send(h, "GET", "/host/"+code, nil, host),
		"classement": send(h, "GET", "/games/"+code+"/leaderboard", nil),
	}
	for name, rr := range pages {
		body := rr.Body.String()
		if rr.Code != http.StatusOK {
			t.Errorf("%s : status %d", name, rr.Code)
		}
		if strings.Contains(body, "Bonne réponse") || strings.Contains(body, `class="correct"`) {
			t.Errorf("%s : la bonne réponse apparaît avant la fermeture", name)
		}
	}
	// html/template écrit « + » en « &#43; » : on compare le texte tel que l'utilisateur le voit.
	if body := html.UnescapeString(pages["joueur"].Body.String()); !strings.Contains(body, "Combien font 2 + 2 ?") || !strings.Contains(body, "Quatre") {
		t.Errorf("page joueur sans la question ou les choix")
	}
	send(h, "POST", "/host/"+code+"/next", url.Values{}, host) // fermeture
	for name, rr := range map[string]*httptest.ResponseRecorder{
		"joueur": send(h, "GET", "/play/"+code, nil, players["Raph"]),
		"hôte":   send(h, "GET", "/host/"+code, nil, host),
	} {
		if !strings.Contains(rr.Body.String(), "Bonne réponse : Quatre") {
			t.Errorf("%s : bonne réponse absente après fermeture", name)
		}
	}
}

// R17 à R19 via HTTP : le navigateur n'envoie que les index ; statuts cohérents.
func TestAnswer_HTTP(t *testing.T) {
	h, s, code, host, players := setup(t, "Raph", "Léa")
	send(h, "POST", "/host/"+code+"/start", url.Values{}, host)
	path := "/play/" + code + "/answer"
	tests := []struct {
		name             string
		question, choice string
		cookies          []*http.Cookie
		wantStatus       int
	}{
		{"sans cookie joueur", "0", "1", nil, http.StatusForbidden},
		{"sans cookie joueur ET formulaire invalide : l'identité d'abord", "x", "abc", nil, http.StatusForbidden},
		{"cookie hôte n'est pas un joueur", "0", "1", []*http.Cookie{{Name: "player_" + code, Value: host.Value}}, http.StatusForbidden},
		{"choix pas un nombre", "0", "abc", []*http.Cookie{players["Raph"]}, http.StatusBadRequest},
		{"choix hors limites", "0", "9", []*http.Cookie{players["Raph"]}, http.StatusBadRequest},
		{"mauvaise question", "1", "0", []*http.Cookie{players["Raph"]}, http.StatusConflict},
		{"réponse valide", "0", "1", []*http.Cookie{players["Raph"]}, http.StatusSeeOther},
		{"2e réponse", "0", "0", []*http.Cookie{players["Raph"]}, http.StatusConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rr := send(h, "POST", path, url.Values{"question": {tc.question}, "choice": {tc.choice}}, tc.cookies...)
			if rr.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rr.Code, tc.wantStatus)
			}
		})
	}
	var count int
	_ = s.With(code, func(g *game.Game) error { count = g.AnswerCount(); return nil })
	if count != 1 {
		t.Errorf("AnswerCount() = %d, want 1", count)
	}
}

// R22 à R24 : la page classement liste tout le monde ; code inconnu → 404.
func TestLeaderboard_HTTP(t *testing.T) {
	h, _, code, host, players := setup(t, "Raph", "Léa")
	send(h, "POST", "/host/"+code+"/start", url.Values{}, host)
	send(h, "POST", "/play/"+code+"/answer", url.Values{"question": {"0"}, "choice": {"1"}}, players["Raph"])
	send(h, "POST", "/host/"+code+"/next", url.Values{}, host)
	rr := send(h, "GET", "/games/"+code+"/leaderboard", nil)
	body := rr.Body.String()
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	iRaph, iLea := strings.Index(body, "Raph"), strings.Index(body, "Léa")
	if iRaph < 0 || iLea < 0 || iRaph > iLea || !strings.Contains(body, "1000") {
		t.Errorf("classement attendu : Raph (1000) avant Léa (0)")
	}
	if rr := send(h, "GET", "/games/ZZZZZZ/leaderboard", nil); rr.Code != http.StatusNotFound {
		t.Errorf("code inconnu : status %d, want 404", rr.Code)
	}
}

// Sécurité : un pseudo contenant du HTML est échappé (pas d'injection de script).
func TestPseudoIsEscaped(t *testing.T) {
	h, _, code, host, _ := setup(t, "<b>x</b>")
	body := send(h, "GET", "/host/"+code, nil, host).Body.String()
	if strings.Contains(body, "<b>x</b>") || !strings.Contains(body, "&lt;b&gt;x&lt;/b&gt;") {
		t.Errorf("pseudo non échappé dans la page hôte")
	}
}

// Page joueur sans cookie valide → 403.
func TestPlayView_Forbidden(t *testing.T) {
	h, _, code, _, _ := setup(t, "Raph")
	if rr := send(h, "GET", "/play/"+code, nil); rr.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", rr.Code)
	}
}

func TestStaticCSS(t *testing.T) {
	h := New(store.New(rand.Reader), questions)
	rr := send(h, "GET", "/static/style.css", nil)
	if rr.Code != http.StatusOK || !strings.HasPrefix(rr.Header().Get("Content-Type"), "text/css") {
		t.Errorf("status = %d, Content-Type = %q", rr.Code, rr.Header().Get("Content-Type"))
	}
}
