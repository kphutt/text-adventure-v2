package funcheck

import (
	"reflect"
	"strings"
	"testing"
	"text-adventure-v2/combat/engine"
)

func TestFunCheckRepeats(t *testing.T) {
	first, second := Fights(Trial{}), Fights(Trial{})
	if !reflect.DeepEqual(first, second) {
		t.Error("the same fights gave different results")
	}
}

func TestFunCheckGrid(t *testing.T) {
	starts := map[[2]float64][]int{}
	for _, f := range Fights(Trial{}) {
		start := [2]float64{f.PlayerX, f.EnemyX}
		starts[start] = append(starts[start], f.Reaction)
	}
	if len(starts) != 55 {
		t.Errorf("got %d start positions, want 55", len(starts))
	}
	for start, reactions := range starts {
		if !reflect.DeepEqual(reactions, []int{6, 9}) { // 200 and 300 ms
			t.Errorf("start %v has reactions %v, want 6 and 9 ticks", start, reactions)
		}
	}
}

// If the player can't reach the enemy from some start, the numbers describe the script, not the game.
// Falling out of the arena is the game's fault, so the report counts it and this test allows it.
func TestFunCheckPlayerReachesEnemy(t *testing.T) {
	for _, f := range Fights(Trial{}) {
		if !f.Won && !f.LeftArena {
			t.Errorf("no win in %d ticks from player x=%v, enemy x=%v, reaction %d ticks",
				f.Ticks, f.PlayerX, f.EnemyX, f.Reaction)
		}
		if f.Won && f.LeftArena {
			t.Errorf("won from player x=%v, enemy x=%v, but marked as out of the arena", f.PlayerX, f.EnemyX)
		}
	}
}

// Both start side by side, so a 1 HP enemy falls to the first swing: tick 1, plus any input delay.
// 1000 hits don't fit in three minutes, so that fight can't be won.
func TestFightTimeIsExact(t *testing.T) {
	beside := Fight{PlayerX: 60, EnemyX: 79}
	for _, c := range []struct {
		trial Trial
		won   bool
		ticks int
	}{
		{Trial{EnemyHP: 1}, true, 1},
		{Trial{EnemyHP: 1, InputDelay: 4}, true, 5},
		{Trial{EnemyHP: 1000}, false, 180 * 30},
	} {
		if f := play(c.trial, beside); f.Won != c.won || f.Ticks != c.ticks {
			t.Errorf("%+v: won %v in %d ticks, want %v in %d", c.trial, f.Won, f.Ticks, c.won, c.ticks)
		}
	}
}

// Whole fights, counted again here without play or the engine's own tick counter.
func TestFightTimeMatchesReplay(t *testing.T) {
	for _, f := range Fights(Trial{}) {
		e := engine.NewEngine()
		e.Player.Pos.X, e.Enemy.Pos.X = f.PlayerX, f.EnemyX
		player, ticks := middlePlayer{reaction: f.Reaction}, 0
		for ; e.Enemy.Alive && ticks < 180*30; ticks++ {
			e.Tick(player.decide(e.Player, e.Enemy))
		}
		if f.Ticks != ticks || f.Won == e.Enemy.Alive {
			t.Errorf("%+v, but the replay took %d ticks and the enemy's life is %v", f, ticks, e.Enemy.Alive)
		}
	}
}

// Every key shows on the tick it reaches the engine.
func TestPressTimeIsExact(t *testing.T) {
	for _, delay := range []int{0, 4} {
		want := []Press{{"move", 1 + delay}, {"jump", 1 + delay}, {"attack", 1 + delay}}
		if got := Presses(Trial{InputDelay: delay}); !reflect.DeepEqual(got, want) {
			t.Errorf("input %d ticks late: got %v, want %v", delay, got, want)
		}
	}
}

func TestFunCheckFlagsSlowInput(t *testing.T) {
	// One tick is 33 ms. Two late ticks make 100 ms, the most the target allows.
	for delay, want := range map[int]bool{0: true, 2: true, 3: false, 4: false, 40: false} {
		if m := Response(Presses(Trial{InputDelay: delay})); m.Pass != want {
			t.Errorf("input %d ticks late: pass = %v (%s), want %v", delay, m.Pass, m.Value, want)
		}
	}
}

func TestResponseTakesSlowestPress(t *testing.T) {
	for _, presses := range [][]Press{
		{{"move", 6}, {"jump", 1}, {"attack", 1}},
		{{"move", 1}, {"jump", 6}, {"attack", 1}},
		{{"move", 1}, {"jump", 1}, {"attack", 6}},
	} {
		if m := Response(presses); m.Value != "200 ms" || m.Pass {
			t.Errorf("Response(%v) = %+v, want 200 ms and a miss", presses, m)
		}
	}
}

func TestFunCheckFlagsShortFight(t *testing.T) {
	// The outer fights are far off, so only the middle one, the median, can decide.
	for ticks, want := range map[int]bool{3 * 30: false, 30*30 - 1: false, 30 * 30: true, 90 * 30: true, 90*30 + 1: false} {
		fights := []Fight{{Won: true, Ticks: maxTicks}, {Won: true, Ticks: 1}, {Won: true, Ticks: ticks}}
		if m := FightLength(fights); m.Pass != want {
			t.Errorf("%d-tick fight: pass = %v (%s), want %v", ticks, m.Pass, m.Value, want)
		}
	}
}

func TestFightLengthValue(t *testing.T) {
	odd := []Fight{{Ticks: 5400, LeftArena: true}, {Won: true, Ticks: 30}, {Won: true, Ticks: 90}}
	even := []Fight{{Won: true, Ticks: 150}, {Won: true, Ticks: 30}, {Won: true, Ticks: 90}, {Ticks: 5400}}
	for want, fights := range map[string][]Fight{
		"3.0 s (median; won 2 of 3, fell out of the arena in 1)": odd,
		"4.0 s (median; won 3 of 4, fell out of the arena in 0)": even,
	} {
		if m := FightLength(fights); m.Value != want {
			t.Errorf("got %q, want %q", m.Value, want)
		}
	}
}

func TestFunCheckReport(t *testing.T) {
	good := Measure{Name: "good", Value: "1 s", Target: "2 s or less", Pass: true}
	bad := Measure{Name: "bad", Value: "3 s", Target: "2 s or less"}
	for _, c := range []struct {
		in   []Measure
		want bool
	}{{[]Measure{good, good}, true}, {[]Measure{bad, good}, false}, {[]Measure{good, bad}, false}} {
		var out strings.Builder
		if got := Report(&out, c.in); got != c.want {
			t.Errorf("Report(%v) = %v, want %v", c.in, got, c.want)
		}
		for i, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
			word := map[bool]string{true: "pass", false: "miss"}[c.in[i].Pass]
			if !strings.Contains(line, c.in[i].Value) || !strings.Contains(line, c.in[i].Target) || !strings.Contains(line, word) {
				t.Errorf("line %q lacks the value, the target or %q", line, word)
			}
		}
	}
}
