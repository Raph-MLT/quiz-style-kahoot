package game

import (
	"errors"
	"time"
)

// Clock donne l'heure : la vraie en production, une fausse (avancée à la main) dans les tests.
type Clock interface{ Now() time.Time }

// RealClock : l'heure du système.
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

// Option règle une partie à sa création.
type Option func(*Game)

// ErrTimeUp : réponse reçue après la fin du temps (B1).
var ErrTimeUp = errors.New("temps écoulé")

// WithTimer active le chronomètre : chaque question dure d (B1).
func WithTimer(c Clock, d time.Duration) Option {
	return func(g *Game) { g.clock, g.duration = c, d }
}

// deadline : fin de la question en cours (seulement avec chrono).
func (g *Game) deadline() time.Time { return g.openedAt.Add(g.duration) }

// expired : le temps de la question ouverte est écoulé ? Le serveur fait foi (B1).
func (g *Game) expired() bool {
	return g.clock != nil && g.state == QuestionOpen && !g.clock.Now().Before(g.deadline())
}

// Tick ferme la question si son temps est écoulé (appelé à chaque requête).
func (g *Game) Tick() {
	if g.expired() {
		g.state = QuestionClosed
		g.version++
	}
}

// TimeLeft renvoie le temps restant de la question ouverte, s'il y a un chrono.
func (g *Game) TimeLeft() (time.Duration, bool) {
	if g.clock == nil || g.state != QuestionOpen {
		return 0, false
	}
	return max(g.deadline().Sub(g.clock.Now()), 0), true
}

// points d'une réponse : 0 si fausse ; sans chrono 1000 (R21) ;
// avec chrono 500 + 500 × restant / durée, arrondi en dessous (B1).
func (g *Game) points(correct bool) int {
	if !correct {
		return 0
	}
	if g.clock == nil {
		return Points(true)
	}
	left := int64(g.deadline().Sub(g.clock.Now()))
	return 500 + int(500*left/int64(g.duration))
}
