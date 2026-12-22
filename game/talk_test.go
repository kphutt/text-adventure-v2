package game

import (
	"strings"
	"testing"
	"text-adventure-v2/world"
)

// createLayoutWithNPC puts the player in a room with a hermit. The key is north-west, a sword is
// south and the treasure is east.
func createLayoutWithNPC() *Game {
	here := createRoomWithExits("Hall")
	here.NPC = &world.NPC{Name: "old hermit", Intro: "A hermit sits here.", Greeting: "Hello."}
	keyRoom := &world.Room{Name: "Attic", X: -1, Y: -1, Items: []*world.Item{{Name: "key"}}}
	swordRoom := &world.Room{Name: "Cellar", Y: 1, Items: []*world.Item{{Name: "sword"}}}
	treasureRoom := &world.Room{Name: "Treasure Room", X: 1, Items: []*world.Item{{Name: "treasure"}}}
	g := &Game{
		Player:       &world.Player{Location: here},
		AllRooms:     map[string]*world.Room{},
		VisitedRooms: map[string]bool{"Hall": true},
	}
	for _, room := range []*world.Room{here, keyRoom, swordRoom, treasureRoom} {
		g.AllRooms[room.Name] = room
	}
	return g
}

func TestTalk_GivesEachClueInTurnThenRepeats(t *testing.T) {
	g := createLayoutWithNPC()
	want := []string{
		"The old hermit says: \"Hello.\nThe key? Look north-west of here, in the Attic.\"",
		"The old hermit says: \"The sword? Look south of here, in the Cellar.\"",
		"The old hermit says: \"The treasure is east of here, behind a locked door.\"",
		"The old hermit says: \"The key? Look north-west of here, in the Attic.\"",
	}
	for i, w := range want {
		msg, over := g.HandleCommand("talk")
		if msg != w || over {
			t.Errorf("talk %d: got %q (over=%v), want %q", i+1, msg, over, w)
		}
	}
	if g.Turns != len(want) {
		t.Errorf("each talk should cost a turn: got %d, want %d", g.Turns, len(want))
	}
}

func TestTalk_CluesFollowTheItems(t *testing.T) {
	g := createLayoutWithNPC()
	g.AllRooms["Attic"].Items = nil
	g.Player.Inventory = []*world.Item{{Name: "key"}}
	if msg, _ := g.HandleCommand("talk"); strings.Contains(msg, "key") {
		t.Errorf("no clue is needed for an item the player holds, got %q", msg)
	}

	g.HandleCommand("drop key")
	g.AllRooms["Cellar"].Items = nil
	g.Player.Location.NPC.Talks = 2 // only two clues are left, so this is the first one again
	if msg, _ := g.HandleCommand("talk"); !strings.Contains(msg, "The key? It is right here.") {
		t.Errorf("a dropped item should be pointed out, got %q", msg)
	}
}

func TestTalk_NothingLeftToSay(t *testing.T) {
	g := createSimpleLayout()
	g.Player.Location.NPC = &world.NPC{Name: "talking rat", Talks: 3}
	if msg, _ := g.HandleCommand("talk"); !strings.Contains(msg, "nothing more to tell you") {
		t.Errorf("got %q", msg)
	}
}

func TestTalk_ByName(t *testing.T) {
	g := createLayoutWithNPC()
	for _, cmd := range []string{"talk hermit", "talk to hermit", "talk to the old hermit", "TALK Hermit"} {
		if msg, _ := g.HandleCommand(cmd); !strings.HasPrefix(msg, "The old hermit says") {
			t.Errorf("%q: got %q", cmd, msg)
		}
	}
	turns := g.Turns
	if msg, _ := g.HandleCommand("talk to the king"); msg != "There is no king here." {
		t.Errorf("got %q", msg)
	}
	g.Player.Location = g.AllRooms["Cellar"]
	if msg, _ := g.HandleCommand("talk"); msg != "There is nobody here to talk to." {
		t.Errorf("got %q", msg)
	}
	if g.Turns != turns {
		t.Error("talking to nobody should not cost a turn")
	}
}

func TestLook_ShowsCharacter(t *testing.T) {
	g := createLayoutWithNPC()
	if look := g.Look(); !strings.Contains(look, "A hermit sits here. Type talk to speak.") {
		t.Errorf("got %q", look)
	}
	g.Player.Location = g.AllRooms["Cellar"]
	if look := g.Look(); strings.Contains(look, "talk") {
		t.Errorf("an empty room should not mention talking, got %q", look)
	}
}

func TestCompass(t *testing.T) {
	for want, at := range map[string][2]int{
		"north": {0, -2}, "south": {0, 1}, "east": {3, 0}, "west": {-1, 0},
		"north-east": {1, -1}, "north-west": {-1, -1}, "south-east": {1, 1}, "south-west": {-2, 1},
	} {
		if got := compass(&world.Room{}, &world.Room{X: at[0], Y: at[1]}); got != want {
			t.Errorf("room at %v: got %q, want %q", at, got, want)
		}
	}
}

// TestGeneratedDungeons_CluesAreTrue checks the advice against real dungeons, not a hand-made one.
func TestGeneratedDungeons_CluesAreTrue(t *testing.T) {
	for i := 0; i < 100; i++ {
		g := NewGame()
		var keyRoom string
		for _, room := range g.AllRooms {
			if room.NPC != nil {
				g.Player.Location = room
			}
			for _, item := range room.Items {
				if item.Name == "key" {
					keyRoom = room.Name
				}
			}
		}
		if msg, _ := g.HandleCommand("talk"); !strings.Contains(msg, "The key? Look ") || !strings.Contains(msg, "in the "+keyRoom+".") {
			t.Fatalf("the key is in %q, but the clue was %q", keyRoom, msg)
		}
	}
}
