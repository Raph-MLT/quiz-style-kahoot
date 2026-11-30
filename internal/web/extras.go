package web

import (
	"crypto/rand"
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"quiz/internal/game"
	"quiz/internal/history"
)

// ---------- Animateur (H1) ----------

const ownerCookie = "animateur"

var ownerRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

// ownerOf renvoie l'identifiant d'animateur du navigateur ("" s'il n'en a pas).
func ownerOf(r *http.Request) string {
	if v := cookieValue(r, ownerCookie); ownerRe.MatchString(v) {
		return v
	}
	return ""
}

// ensureOwner renvoie l'identifiant d'animateur, et en crée un (cookie d'un an) s'il manque.
func (s *server) ensureOwner(w http.ResponseWriter, r *http.Request) string {
	if owner := ownerOf(r); owner != "" {
		return owner
	}
	owner, err := game.NewToken(rand.Reader)
	if err != nil {
		log.Printf("cookie animateur : %v", err)
		return ""
	}
	http.SetCookie(w, &http.Cookie{Name: ownerCookie, Value: owner, Path: "/", MaxAge: 365 * 24 * 3600,
		HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return owner
}

// startGame crée la partie, retient à qui elle est, pose le cookie hôte et redirige.
func (s *server) startGame(w http.ResponseWriter, r *http.Request, owner string, questions []game.Question, quizID, title string) {
	code, host, err := s.store.Create(questions)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.mu.Lock()
	s.meta[code] = gameMeta{owner: owner, quizID: quizID, title: title}
	s.mu.Unlock()
	setCookie(w, "host_"+code, host)
	http.Redirect(w, r, "/host/"+code, http.StatusSeeOther)
}

// recordGame enregistre une partie terminée dans l'historique de son animateur (une seule fois).
func (s *server) recordGame(rec history.GameRecord) {
	s.mu.Lock()
	m, ok := s.meta[rec.Code]
	delete(s.meta, rec.Code)
	s.mu.Unlock()
	if !ok || s.hist == nil || m.owner == "" {
		return
	}
	rec.QuizTitle = m.title
	if _, err := s.hist.SaveGame(m.owner, rec); err != nil {
		log.Printf("historique : partie %s non enregistrée : %v", rec.Code, err)
	}
}

// quizTitle : nom du fichier sans dossier ni « .pdf », 80 caractères au plus.
func quizTitle(filename string) string {
	t := strings.TrimSpace(strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename)))
	if t == "" || t == "." {
		return "Quiz sans titre"
	}
	if utf8.RuneCountInString(t) > 80 {
		t = string([]rune(t)[:80])
	}
	return t
}

// ---------- Limite de coût ----------

// allowGeneration : au plus maxGen générations sur la dernière heure (0 = illimité).
func (s *server) allowGeneration() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.maxGen <= 0 {
		return true
	}
	cutoff := s.clock.Now().Add(-time.Hour)
	recent := s.genTimes[:0]
	for _, t := range s.genTimes {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	s.genTimes = recent
	if len(s.genTimes) >= s.maxGen {
		return false
	}
	s.genTimes = append(s.genTimes, s.clock.Now())
	return true
}

// ---------- Actualisation automatique (B2) ----------

// version renvoie le compteur de la partie : tout changement (vue hôte) ou seulement
// les étapes (vue=joueur). Aucune information secrète : juste un nombre.
func (s *server) version(w http.ResponseWriter, r *http.Request) {
	var v int
	err := s.store.With(r.PathValue("code"), func(g *game.Game) error {
		if r.URL.Query().Get("vue") == "joueur" {
			v = g.StageVersion()
		} else {
			v = g.Version()
		}
		return nil
	})
	if err != nil {
		http.Error(w, "partie introuvable", statusFor(err))
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, v)
}

// ---------- Relecture des questions (H2) ----------

const maxChoiceSlots = 4

type editQuestion struct {
	Index int
	Text  string
	Slots []editSlot
}

type editSlot struct {
	Index   int
	Value   string
	Checked bool
}

func (s *server) editQuestions(w http.ResponseWriter, r *http.Request) {
	code := game.NormalizeCode(r.PathValue("code"))
	token := cookieValue(r, "host_"+code)
	var qs []game.Question
	err := s.store.With(code, func(g *game.Game) error {
		var err error
		qs, err = g.Questions(token)
		return err
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	p := page{Code: code}
	for i, q := range qs {
		e := editQuestion{Index: i, Text: q.Text}
		for j := 0; j < maxChoiceSlots; j++ {
			slot := editSlot{Index: j, Checked: j == q.Answer}
			if j < len(q.Choices) {
				slot.Value = q.Choices[j]
			}
			e.Slots = append(e.Slots, slot)
		}
		p.Edit = append(p.Edit, e)
	}
	s.render(w, http.StatusOK, "edit.html", p)
}

func (s *server) saveQuestions(w http.ResponseWriter, r *http.Request) {
	code := game.NormalizeCode(r.PathValue("code"))
	token := cookieValue(r, "host_"+code)
	qs, err := readEditForm(r)
	if err == nil {
		err = s.store.With(code, func(g *game.Game) error { return g.SetQuestions(token, qs) })
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	s.mu.Lock()
	m := s.meta[code]
	s.mu.Unlock()
	if s.hist != nil && m.quizID != "" {
		if err := s.hist.UpdateQuiz(m.owner, m.quizID, qs); err != nil {
			log.Printf("historique : quiz %s non mis à jour : %v", m.quizID, err)
		}
	}
	http.Redirect(w, r, "/host/"+code, http.StatusSeeOther)
}

// readEditForm reconstruit les questions du formulaire. Les cases de choix vides sont
// retirées ; la bonne réponse suit son choix (case 2 → index 1 si la case 1 est vide).
// Une bonne réponse cochée sur une case vide donne -1 : refusée par ValidateQuestions.
func readEditForm(r *http.Request) ([]game.Question, error) {
	count, err := strconv.Atoi(r.FormValue("count"))
	if err != nil || count < 1 || count > 100 {
		return nil, errBadForm
	}
	qs := make([]game.Question, count)
	for i := range qs {
		answerSlot, _ := strconv.Atoi(r.FormValue(fmt.Sprintf("q%d_answer", i)))
		q := game.Question{Text: strings.TrimSpace(r.FormValue(fmt.Sprintf("q%d_text", i))), Answer: -1}
		for j := 0; j < maxChoiceSlots; j++ {
			c := strings.TrimSpace(r.FormValue(fmt.Sprintf("q%d_c%d", i, j)))
			if c == "" {
				continue
			}
			if j == answerSlot {
				q.Answer = len(q.Choices)
			}
			q.Choices = append(q.Choices, c)
		}
		qs[i] = q
	}
	return qs, nil
}

// ---------- Historique (H1, H3) ----------

type quizView struct {
	ID, Title, Date string
	Count           int
}

type gameView struct {
	ID, Code, Title, Date, Winner string
	Players                       int
}

type detailView struct {
	ID, Code, Title, Date string
	Leaderboard           []game.Entry
	Questions             []questionView
}

type questionView struct {
	Num     int
	Text    string
	Correct string
	Percent int
	Rows    []responseRow
}

type responseRow struct {
	Pseudo, Choice string
	OK             bool
}

const dateFormat = "02/01/2006 15:04"

func (s *server) historyList(w http.ResponseWriter, r *http.Request) {
	if s.hist == nil {
		s.fail(w, errNoHistory)
		return
	}
	p := page{}
	if owner := ownerOf(r); owner != "" {
		quizzes, err1 := s.hist.Quizzes(owner)
		games, err2 := s.hist.Games(owner)
		if err := firstErr(err1, err2); err != nil {
			s.fail(w, err)
			return
		}
		for _, q := range quizzes {
			p.Quizzes = append(p.Quizzes, quizView{ID: q.ID, Title: q.Title, Date: q.Created.Format(dateFormat), Count: len(q.Questions)})
		}
		for _, g := range games {
			v := gameView{ID: g.ID, Code: g.Code, Title: g.QuizTitle, Date: g.Finished.Format(dateFormat), Players: len(g.Leaderboard)}
			if len(g.Leaderboard) > 0 {
				v.Winner = g.Leaderboard[0].Pseudo
			}
			p.Games = append(p.Games, v)
		}
	}
	s.render(w, http.StatusOK, "history.html", p)
}

// loadRecord renvoie une partie de l'animateur du navigateur (404 sinon, même si elle
// existe chez quelqu'un d'autre).
func (s *server) loadRecord(r *http.Request) (history.GameRecord, error) {
	if s.hist == nil {
		return history.GameRecord{}, errNoHistory
	}
	return s.hist.Game(ownerOf(r), r.PathValue("id"))
}

func (s *server) historyGame(w http.ResponseWriter, r *http.Request) {
	rec, err := s.loadRecord(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	d := &detailView{ID: rec.ID, Code: rec.Code, Title: rec.QuizTitle, Date: rec.Finished.Format(dateFormat), Leaderboard: rec.Leaderboard}
	for i, q := range rec.Report {
		v := questionView{Num: i + 1, Text: q.Text, Correct: q.Choices[q.Answer]}
		ok := 0
		for _, resp := range q.Responses {
			row := responseRow{Pseudo: resp.Pseudo, Choice: "—", OK: resp.Choice == q.Answer}
			if resp.Choice >= 0 {
				row.Choice = q.Choices[resp.Choice]
			}
			if row.OK {
				ok++
			}
			v.Rows = append(v.Rows, row)
		}
		if len(q.Responses) > 0 {
			v.Percent = ok * 100 / len(q.Responses)
		}
		d.Questions = append(d.Questions, v)
	}
	s.render(w, http.StatusOK, "game_detail.html", page{Detail: d})
}

func (s *server) historyCSV(w http.ResponseWriter, r *http.Request) {
	rec, err := s.loadRecord(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="partie-%s.csv"`, rec.Code))
	cw := csv.NewWriter(w)
	cw.Write([]string{"question", "pseudo", "réponse", "correct"})
	for _, q := range rec.Report {
		for _, resp := range q.Responses {
			choice, correct := "", "non"
			if resp.Choice >= 0 {
				choice = q.Choices[resp.Choice]
			}
			if resp.Choice == q.Answer {
				correct = "oui"
			}
			cw.Write([]string{csvSafe(q.Text), csvSafe(resp.Pseudo), csvSafe(choice), correct})
		}
	}
	cw.Flush()
}

// csvSafe neutralise les cellules qu'un tableur prendrait pour une formule (=, +, -, @).
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// playQuiz relance une partie avec un quiz enregistré : l'IA n'est pas rappelée.
func (s *server) playQuiz(w http.ResponseWriter, r *http.Request) {
	if s.hist == nil {
		s.fail(w, errNoHistory)
		return
	}
	owner := ownerOf(r)
	q, err := s.hist.Quiz(owner, r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	s.startGame(w, r, owner, q.Questions, q.ID, q.Title)
}

func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
