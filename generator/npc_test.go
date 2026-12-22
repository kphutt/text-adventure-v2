package generator

import (
	"testing"
	"text-adventure-v2/world"
)

func collectRooms(room *world.Room, seen map[*world.Room]bool) {
	if seen[room] {
		return
	}
	seen[room] = true
	for _, exit := range room.Exits {
		collectRooms(exit.Room, seen)
	}
}

func TestGenerate_PlacesOneCharacterThePlayerCanReach(t *testing.T) {
	names := map[string]bool{}
	for i := 0; i < 200; i++ {
		start, err := Generate(DefaultConfig())
		if err != nil {
			t.Fatal(err)
		}
		rooms := map[*world.Room]bool{}
		collectRooms(start, rooms)
		found := 0
		for room := range rooms {
			if room.NPC == nil {
				continue
			}
			found++
			names[room.NPC.Name] = true
			if room == start || len(room.Items) > 0 {
				t.Errorf("%s is in %q, which is the start room or holds an item", room.NPC.Name, room.Name)
			}
			if _, err := validatorBfs(start, room, false); err != nil {
				t.Errorf("%s in %q cannot be reached without the key", room.NPC.Name, room.Name)
			}
		}
		if found != 1 {
			t.Fatalf("want exactly one character, found %d", found)
		}
	}
	if len(names) != len(npcPool) {
		t.Errorf("200 worlds used only %d of %d characters", len(names), len(npcPool))
	}
}

func TestPlaceNPC_EachWorldGetsItsOwnCopy(t *testing.T) {
	start, allRooms := buildLinearRooms(2)
	placeNPC(start, allRooms)
	allRooms["B"].NPC.Talks = 5
	for _, npc := range npcPool {
		if npc.Talks != 0 {
			t.Fatal("talking in one game must not change the shared pool")
		}
	}
}

func TestPlaceNPC_NoFreeRoom(t *testing.T) {
	start, allRooms := buildLinearRooms(2)
	allRooms["B"].Items = []*world.Item{{Name: "sword"}}
	placeNPC(start, allRooms)
	if start.NPC != nil || allRooms["B"].NPC != nil {
		t.Error("no character should be placed when no room is free")
	}
}
