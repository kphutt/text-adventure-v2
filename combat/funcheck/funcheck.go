// Package funcheck plays the combat prototype with a scripted player and measures the fights.
// The measures and where their targets come from: docs/design/combat/fun-check.md.
package funcheck

import (
	"fmt"
	"io"
	"math"
	"slices"
	"text-adventure-v2/combat/engine"
)

const maxTicks = 180 * engine.TickRate // a fight still going after three minutes is a stalemate

// Trial holds what-if settings. The zero value is the game as it is.
type Trial struct {
	InputDelay int // extra ticks before a key press reaches the engine
	EnemyHP    int // 0 keeps the game's own value
}

// Fight is one start position and how the fight from it went.
type Fight struct {
	PlayerX, EnemyX float64
	Reaction        int // ticks the player is late in seeing the enemy
	Won             bool
	LeftArena       bool // fell out of the world: a fault in the game, not in the player
	Ticks           int
}

// Measure is one line of the report.
type Measure struct {
	Name, Value, Target string
	Pass                bool
}

// delayLine hands each input on `delay` ticks after it went in.
type delayLine struct {
	delay int
	queue []engine.InputState
}

func (d *delayLine) next(in engine.InputState) engine.InputState {
	d.queue = append(d.queue, in)
	if len(d.queue) <= d.delay {
		return engine.InputState{}
	}
	out := d.queue[0]
	d.queue = d.queue[1:]
	return out
}

// Fights plays a grid of start positions, each with a quick and a slow reaction (200 and 300 ms).
func Fights(t Trial) []Fight {
	var fights []Fight
	for _, enemyX := range []float64{20, 75, 120} { // one platform each
		for playerX := 6.0; playerX <= 142; playerX += 4 {
			if math.Abs(playerX-enemyX) < 40 {
				continue // nobody starts on top of the enemy
			}
			for _, reaction := range []int{6, 9} {
				fights = append(fights, play(t, Fight{PlayerX: playerX, EnemyX: enemyX, Reaction: reaction}))
			}
		}
	}
	return fights
}

func play(t Trial, f Fight) Fight {
	e := engine.NewEngine()
	e.Player.Pos.X, e.Enemy.Pos.X = f.PlayerX, f.EnemyX
	if t.EnemyHP > 0 {
		e.Enemy.HP, e.Enemy.MaxHP = t.EnemyHP, t.EnemyHP
	}
	player, keys := middlePlayer{reaction: f.Reaction}, delayLine{delay: t.InputDelay}
	for e.Result == engine.ResultNone && e.TickCount < maxTicks {
		e.Tick(keys.next(player.decide(e.Player, e.Enemy)))
	}
	f.Won, f.Ticks = e.Result == engine.ResultPlayerWin, e.TickCount
	f.LeftArena = e.Player.Pos.Y > engine.ArenaHeight
	return f
}

// Press is one key and how many ticks went by until the player reacted to it.
type Press struct {
	Key   string
	Ticks int
}

// Presses tries move, jump and attack, each while the player stands free.
func Presses(t Trial) []Press {
	var presses []Press
	for _, c := range []struct {
		key   string
		press engine.InputState
		shown func(before, after engine.Player) bool
	}{
		{"move", engine.InputState{Right: true}, func(b, a engine.Player) bool { return a.Pos.X != b.Pos.X }},
		{"jump", engine.InputState{JumpPress: true}, func(b, a engine.Player) bool { return a.Pos.Y < b.Pos.Y }},
		{"attack", engine.InputState{Attack: true}, func(b, a engine.Player) bool { return a.State == engine.StateAttack }},
	} {
		e := engine.NewEngine()
		for range engine.TickRate { // land first
			e.Tick(engine.InputState{})
		}
		before, keys, ticks := e.Player, delayLine{delay: t.InputDelay}, 1
		for e.Tick(keys.next(c.press)); !c.shown(before, e.Player) && ticks < engine.TickRate; ticks++ {
			e.Tick(keys.next(engine.InputState{}))
		}
		presses = append(presses, Press{c.key, ticks})
	}
	return presses
}

// Response takes the slowest press.
func Response(presses []Press) Measure {
	worst := 0
	for _, p := range presses {
		worst = max(worst, p.Ticks)
	}
	ms := worst * 1000 / engine.TickRate
	return Measure{"press to response", fmt.Sprintf("%d ms", ms), "100 ms or less", ms <= 100}
}

// FightLength takes the median. A stalemate counts at its full length, so it can't be ignored.
func FightLength(fights []Fight) Measure {
	won, left, ticks := 0, 0, []int{}
	for _, f := range fights {
		ticks = append(ticks, f.Ticks)
		if f.Won {
			won++
		}
		if f.LeftArena {
			left++
		}
	}
	slices.Sort(ticks)
	middle := float64(ticks[(len(ticks)-1)/2]+ticks[len(ticks)/2]) / 2 // an even count has two middles
	s := middle / engine.TickRate
	value := fmt.Sprintf("%.1f s (median; won %d of %d, fell out of the arena in %d)", s, won, len(fights), left)
	return Measure{"fight length", value, "30 to 90 s", s >= 30 && s <= 90}
}

// Report prints one line per measure and says whether all of them passed.
func Report(w io.Writer, measures []Measure) bool {
	all := true
	for _, m := range measures {
		word := "pass"
		if !m.Pass {
			word, all = "miss", false
		}
		fmt.Fprintf(w, "%s  %-18s %-60s target %s\n", word, m.Name, m.Value, m.Target)
	}
	return all
}
