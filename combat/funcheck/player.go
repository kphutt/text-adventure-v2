package funcheck

import (
	"math"
	"text-adventure-v2/combat/engine"
)

// PlayerVersion goes up when the scripted player changes, so a moved number with the same version
// means the game changed.
const PlayerVersion = 1

const (
	swingRange = 24 // pixels between centres at which a swing lands
	sameLevel  = 15 // pixels of height difference a swing still covers
	stuckTicks = 45 // give up on a route after this long without getting closer
	retryTicks = 15 // walk the other way for this long before trying again
)

// middlePlayer jumps to the enemy, waits until it is in range, then swings. It uses only what is on
// screen: where both fighters are, and whether the enemy is blinking from a hit. It sees the enemy
// `reaction` ticks late, but always knows where it is itself.
type middlePlayer struct {
	reaction int
	seen     []engine.Enemy
	closest  float64
	stuck    int
	retreat  int
}

func (m *middlePlayer) decide(p engine.Player, now engine.Enemy) engine.InputState {
	m.seen = append(m.seen, now)
	enemy := m.seen[max(0, len(m.seen)-1-m.reaction)]

	px, py := p.Pos.Center()
	ex, ey := enemy.Pos.Center()
	dx, dy := ex-px, ey-py
	in := engine.InputState{Left: dx < 0, Right: dx >= 0, JumpHeld: true}

	if math.Abs(dx) <= swingRange && math.Abs(dy) <= sameLevel {
		m.closest, m.stuck, m.retreat = 0, 0, 0
		if enemy.HurtTimer > 0 {
			return engine.InputState{}
		}
		in.Attack = true // the held direction turns the player to face the enemy
		return in
	}

	in.JumpPress = p.Grounded
	if m.retreat > 0 {
		m.retreat--
		in.Left, in.Right = in.Right, in.Left
		return in
	}
	if d := math.Hypot(dx, dy); m.closest == 0 || d < m.closest-1 {
		m.closest, m.stuck = d, 0
	} else if m.stuck++; m.stuck >= stuckTicks {
		m.closest, m.stuck, m.retreat = 0, 0, retryTicks
	}
	return in
}
