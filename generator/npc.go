package generator

import (
	"math/rand"
	"text-adventure-v2/world"
)

var npcPool = []world.NPC{
	{Name: "old hermit", Intro: "An old hermit sits by a dying fire.", Greeting: "Company! It has been a long time."},
	{Name: "lost mapmaker", Intro: "A lost mapmaker scribbles on a crumpled map.", Greeting: "I drew this place twice. It changed both times."},
	{Name: "talking rat", Intro: "A rat in a tiny waistcoat looks up at you.", Greeting: "Mind the tail, please."},
}

// placeNPC puts one random character in a random room that holds no item. That keeps them out of
// the treasure room, where the game is already over. The start room is left as it is. The
// character only gives clues, so a world with no room to spare goes without one.
func placeNPC(startRoom *world.Room, allRooms map[string]*world.Room) {
	var free []*world.Room
	for _, room := range allRooms {
		if room != startRoom && len(room.Items) == 0 {
			free = append(free, room)
		}
	}
	if len(free) == 0 {
		return
	}
	npc := npcPool[rand.Intn(len(npcPool))]
	free[rand.Intn(len(free))].NPC = &npc
}
