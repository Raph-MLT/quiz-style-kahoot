package game

import (
	"errors"
	"time"
)

// Clock : stub.
type Clock interface{ Now() time.Time }

type Option func(*Game)

var ErrTimeUp = errors.New("stub")

func WithTimer(c Clock, d time.Duration) Option { return func(*Game) {} }
func (g *Game) Tick()                           {}
func (g *Game) TimeLeft() (time.Duration, bool) { return 0, true }
