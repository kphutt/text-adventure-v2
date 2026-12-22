// Command fun-check plays the combat prototype by script and prints each measure with its target.
// It exits 1 if any measure misses.
package main

import (
	"flag"
	"fmt"
	"os"
	"text-adventure-v2/combat/funcheck"
)

func main() {
	var t funcheck.Trial
	flag.IntVar(&t.InputDelay, "input-delay", 0, "what if key presses arrived this many ticks late")
	flag.IntVar(&t.EnemyHP, "enemy-hp", 0, "what if the enemy had this much HP (0 keeps the game's own)")
	flag.Parse()
	if t.InputDelay < 0 || t.EnemyHP < 0 || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}

	fmt.Printf("scripted player v%d\n", funcheck.PlayerVersion)
	if t != (funcheck.Trial{}) {
		fmt.Printf("what-if run, not the real game: input delay %d ticks, enemy HP %d (0 = unchanged)\n", t.InputDelay, t.EnemyHP)
	}
	if !funcheck.Report(os.Stdout, []funcheck.Measure{funcheck.Response(t), funcheck.FightLength(funcheck.Fights(t))}) {
		os.Exit(1)
	}
}
