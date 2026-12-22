package funcheck

import (
	"testing"
	"text-adventure-v2/combat/engine"
)

// facing puts a grounded player at (0, 0) and the enemy's centre dx, dy away from the player's.
func facing(dx, dy float64) (engine.Player, engine.Enemy) {
	p := engine.Player{Pos: engine.Rect{W: 12, H: 20}, Grounded: true}
	return p, engine.Enemy{Pos: engine.Rect{X: dx, Y: dy, W: 12, H: 20}}
}

func TestPlayerSwingsOnlyInRange(t *testing.T) {
	for at, want := range map[[2]float64]bool{
		{24, 0}: true, {25, 0}: false, {-24, 0}: true, {-25, 0}: false,
		{0, 15}: true, {0, 16}: false, {0, -15}: true, {0, -16}: false,
	} {
		m := middlePlayer{}
		in := m.decide(facing(at[0], at[1]))
		if in.Attack != want || in.JumpPress == want {
			t.Errorf("enemy at %v: %+v, want attack %v and jump %v", at, in, want, !want)
		}
	}
}

func TestPlayerWaitsWhileEnemyBlinks(t *testing.T) {
	p, enemy := facing(20, 0)
	enemy.HurtTimer = 0.1
	m := middlePlayer{}
	if in := m.decide(p, enemy); in != (engine.InputState{}) {
		t.Errorf("got %+v, want no keys", in)
	}
}

func TestPlayerSeesEnemyLate(t *testing.T) {
	p, right := facing(100, 0)
	_, left := facing(-100, 0)
	m := middlePlayer{reaction: 6}
	m.decide(p, right)
	for tick := 0; tick <= 6; tick++ {
		if in := m.decide(p, left); in.Left != (tick == 6) {
			t.Errorf("%d ticks after the enemy moved left: %+v", tick, in)
		}
	}
}

// Blocked for 45 ticks, the player walks away for 15, then tries again.
func TestPlayerTurnsBackWhenStuck(t *testing.T) {
	p, enemy := facing(100, 0)
	m := middlePlayer{}
	for tick := 0; tick <= 62; tick++ {
		away := tick >= 46 && tick < 61
		if in := m.decide(p, enemy); in.Left != away || in.Right == away {
			t.Errorf("tick %d: %+v, want walking away %v", tick, in, away)
		}
	}
}
