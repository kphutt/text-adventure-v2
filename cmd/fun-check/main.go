// Command fun-check plays the combat prototype by script and prints each measure with its target.
// It exits 1 if any measure misses.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"text-adventure-v2/combat/funcheck"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run returns the exit code: 0 if every measure passes, 1 on a miss, 2 for flags it can't use.
func run(args []string, out, errOut io.Writer) int {
	var t funcheck.Trial
	flags := flag.NewFlagSet("fun-check", flag.ContinueOnError)
	flags.SetOutput(errOut)
	flags.IntVar(&t.InputDelay, "input-delay", 0, "what if key presses arrived this many ticks late")
	flags.IntVar(&t.EnemyHP, "enemy-hp", 0, "what if the enemy had this much HP (0 keeps the game's own)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if t.InputDelay < 0 || t.EnemyHP < 0 || flags.NArg() > 0 {
		flags.Usage()
		return 2
	}

	fmt.Fprintf(out, "scripted player v%d\n", funcheck.PlayerVersion)
	if t != (funcheck.Trial{}) {
		fmt.Fprintf(out, "what-if run, not the real game: input delay %d ticks, enemy HP %d (0 = unchanged)\n", t.InputDelay, t.EnemyHP)
	}
	measures := []funcheck.Measure{
		funcheck.Response(funcheck.Presses(t)),
		funcheck.FightLength(funcheck.Fights(t)),
	}
	if !funcheck.Report(out, measures) {
		return 1
	}
	return 0
}
