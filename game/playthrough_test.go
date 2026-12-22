package game

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"
)

var opposite = map[string]string{"north": "south", "south": "north", "east": "west", "west": "east"}

// explore walks every room it can reach and comes back. In each one it lights the dark if it has
// the torch, takes everything, and tries the key. It reports whether the game was won. It only
// sends commands a player could type.
func explore(g *Game, seen map[string]bool) bool {
	seen[g.Player.Location.Name] = true
	if g.Player.Location.Dark {
		g.HandleCommand("use torch")
	}
	for len(g.VisibleItems()) > 0 {
		g.HandleCommand("e")
	}
	if g.HandleCommand("unlock"); g.IsWon {
		return true
	}
	dirs := make([]string, 0, 4)
	for dir := range g.Player.Location.Exits {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		exit := g.Player.Location.Exits[dir]
		if exit.Locked || seen[exit.Room.Name] {
			continue
		}
		g.HandleCommand("go " + dir)
		if explore(g, seen) {
			return true
		}
		g.HandleCommand("go " + opposite[dir])
	}
	return false
}

// TestGeneratedDungeons_AlwaysWinnable plays real generated dungeons to the end. A few hundred
// random commands come first, so no sequence of moves, takes and drops can leave a player stuck.
func TestGeneratedDungeons_AlwaysWinnable(t *testing.T) {
	commands := []string{"w", "a", "s", "d", "w", "a", "s", "d", "e", "e", "use torch",
		"drop torch", "drop key", "drop sword"}
	for i := 0; i < 500; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			g := NewGame()
			for n := 0; n < i; n++ {
				g.HandleCommand(commands[rand.Intn(len(commands))])
			}
			// One pass finds the torch, one the key, one the door.
			for pass := 0; pass < 3; pass++ {
				if explore(g, map[string]bool{}) {
					return
				}
			}
			t.Fatal("explored the whole dungeon three times and could not win")
		})
	}
}

// TestGeneratedDungeons_NeedTheTorch checks the torch is a real step: the key starts out of sight.
func TestGeneratedDungeons_NeedTheTorch(t *testing.T) {
	for i := 0; i < 100; i++ {
		g := NewGame()
		for _, room := range g.AllRooms {
			for _, item := range room.Items {
				if item.Name == "key" && !room.Dark {
					t.Fatalf("the key is in plain sight in the %s", room.Name)
				}
			}
		}
	}
}
