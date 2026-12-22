package game

import (
	"fmt"
	"sort"
	"strings"
	"text-adventure-v2/world"
)

// Talk speaks to the character in the current room. Each time, they give the next clue about what
// is still out there, and start over when they run out.
func (g *Game) Talk(name string) (string, bool) {
	npc := g.Player.Location.NPC
	if npc == nil {
		return "There is nobody here to talk to.", false
	}
	name = strings.TrimPrefix(strings.TrimPrefix(name, "to "), "the ")
	if !strings.Contains(npc.Name, name) {
		return "There is no " + name + " here.", false
	}

	clues := g.clues()
	clue := clues[npc.Talks%len(clues)]
	if npc.Talks == 0 {
		clue = npc.Greeting + "\n" + clue
	}
	npc.Talks++
	return fmt.Sprintf("The %s says: \"%s\"", npc.Name, clue), true
}

// clues lists what a character can tell the player right now: where each item still lies, in
// name order, then where the treasure is. There is always at least one.
func (g *Game) clues() []string {
	here := g.Player.Location
	var items []string
	treasure := "I have nothing more to tell you."
	for _, room := range g.AllRooms {
		for _, item := range room.Items {
			switch {
			case item.Name == "treasure":
				treasure = "The treasure is " + compass(here, room) + " of here, behind a locked door."
			case room == here:
				items = append(items, "The "+item.Name+"? It is right here.")
			default:
				items = append(items, "The "+item.Name+"? Look "+compass(here, room)+" of here, in the "+room.Name+".")
			}
		}
	}
	sort.Strings(items)
	return append(items, treasure)
}

// compass names the direction from one room to a different one, such as "north" or "south-east".
func compass(from, to *world.Room) string {
	var parts []string
	if to.Y < from.Y {
		parts = append(parts, "north")
	} else if to.Y > from.Y {
		parts = append(parts, "south")
	}
	if to.X < from.X {
		parts = append(parts, "west")
	} else if to.X > from.X {
		parts = append(parts, "east")
	}
	return strings.Join(parts, "-")
}
