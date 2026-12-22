package funcheck

import (
	"reflect"
	"strings"
	"testing"
	"text-adventure-v2/combat/engine"
)

func TestFunCheckRepeats(t *testing.T) {
	first, second := Fights(Trial{}), Fights(Trial{})
	if len(first) < 100 {
		t.Errorf("got %d fights, want 100 or more", len(first))
	}
	if !reflect.DeepEqual(first, second) {
		t.Error("the same fights gave different results")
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
	}
}

func TestFunCheckFlagsSlowInput(t *testing.T) {
	// One tick is 33 ms. Two late ticks make 100 ms, the most the target allows.
	for delay, want := range map[int]bool{0: true, 2: true, 3: false, 4: false, 40: false} {
		if m := Response(Trial{InputDelay: delay}); m.Pass != want {
			t.Errorf("input %d ticks late: pass = %v (%s), want %v", delay, m.Pass, m.Value, want)
		}
	}
}

func TestFunCheckFlagsShortFight(t *testing.T) {
	// The outer fights are far off, so only the middle one, the median, can decide.
	for seconds, want := range map[int]bool{3: false, 29: false, 30: true, 90: true, 91: false} {
		fights := []Fight{{Won: true, Ticks: maxTicks}, {Won: true, Ticks: 1}, {Won: true, Ticks: seconds * engine.TickRate}}
		if m := FightLength(fights); m.Pass != want {
			t.Errorf("%d-second fight: pass = %v (%s), want %v", seconds, m.Pass, m.Value, want)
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
