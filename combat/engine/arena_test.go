package engine

import "testing"

// playUntilLanding holds input, pressing jump once as soon as the player is grounded.
// It fails if the player gets past a side wall or doesn't land again.
func playUntilLanding(t *testing.T, e *Engine, input InputState) {
	t.Helper()
	jumped := false
	for range 3 * TickRate {
		in := input
		in.JumpPress = e.Player.Grounded && !jumped
		jumped = jumped || in.JumpPress
		e.Tick(in)
		if x := e.Player.Pos.X; x < 4 || x > 156-PlayerWidth {
			t.Fatalf("tick %d: player is past a wall at %+v", e.TickCount, e.Player.Pos)
		}
		if jumped && !in.JumpPress && e.Player.Grounded {
			return
		}
	}
	t.Fatalf("player didn't jump and land; it is at %+v", e.Player.Pos)
}

func TestArena_JumpFromStartStaysInside(t *testing.T) {
	playUntilLanding(t, NewEngine(), InputState{Right: true, JumpHeld: true})
}

func TestArena_JumpFromTopPlatformStaysInside(t *testing.T) {
	for name, input := range map[string]InputState{
		"left":  {Left: true, JumpHeld: true},
		"right": {Right: true, JumpHeld: true},
	} {
		t.Run(name, func(t *testing.T) {
			e := NewEngine()
			e.Player.Pos.X, e.Player.Pos.Y = 74, 24 // standing on platform 4
			e.Tick(InputState{})
			playUntilLanding(t, e, input)
		})
	}
}

// A jump works on the very first tick, before the player lands, and rises higher than any other.
func TestArena_FirstTickJumpStaysInside(t *testing.T) {
	for name, input := range map[string]InputState{
		"left":  {Left: true, JumpHeld: true},
		"right": {Right: true, JumpHeld: true},
	} {
		t.Run(name, func(t *testing.T) {
			e := NewEngine()
			first := input
			first.JumpPress = true
			e.Tick(first)
			if e.Player.VelY >= 0 {
				t.Fatal("the first-tick jump didn't happen")
			}
			playUntilLanding(t, e, input)
		})
	}
}

// A jump from the floor beside a wall goes straight up and lands on the same spot.
func TestArena_FloorJumpBesideWall(t *testing.T) {
	for name, c := range map[string]struct {
		x     float64
		input InputState
	}{
		"left":  {4, InputState{Left: true, JumpHeld: true}},
		"right": {144, InputState{Right: true, JumpHeld: true}},
	} {
		t.Run(name, func(t *testing.T) {
			e := NewEngine()
			e.Player.Pos.X, e.Player.Pos.Y = c.x, 92
			e.Tick(InputState{})
			playUntilLanding(t, e, c.input)
			assertNear(t, "X", e.Player.Pos.X, c.x, 0.001)
			assertNear(t, "Y", e.Player.Pos.Y, 92, 0.001)
		})
	}
}
