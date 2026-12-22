package game

import (
	"strings"
	"testing"
	"text-adventure-v2/world"
)

// inDarkRoom puts the player in the dark room, with the torch if carrying is true.
func inDarkRoom(carrying bool) *Game {
	g := createLayoutWithDarkRoom()
	if carrying {
		g.HandleCommand("go west")
		g.HandleCommand("take torch")
		g.HandleCommand("go east")
	}
	g.HandleCommand("go east")
	return g
}

func TestDarkRoom_HidesItemsButNotExits(t *testing.T) {
	g := inDarkRoom(false)
	look := g.Look()
	if !strings.Contains(look, "pitch dark") || !strings.Contains(look, "- west") {
		t.Errorf("dark room should say it is dark and still list exits, got %q", look)
	}
	if strings.Contains(look, "key") || strings.Contains(look, "This is Room C.") {
		t.Errorf("dark room should hide its items and description, got %q", look)
	}

	turns := g.Turns
	for _, cmd := range []string{"take key", "take", "e"} {
		if msg, _ := g.HandleCommand(cmd); msg != tooDarkMsg {
			t.Errorf("%q in the dark: got %q, want %q", cmd, msg, tooDarkMsg)
		}
	}
	if g.Turns != turns || len(g.Player.Inventory) != 0 {
		t.Error("failed takes in the dark should cost no turn and add nothing")
	}

	if g.HandleCommand("go west"); g.Player.Location.Name != "Room B" {
		t.Error("the player should be able to walk out of a dark room")
	}
}

func TestUseTorch_LightsRoomForGood(t *testing.T) {
	for _, cmd := range []string{"use torch", "USE Torch", "u"} {
		g := inDarkRoom(true)
		turns := g.Turns
		msg, over := g.HandleCommand(cmd)
		if !strings.Contains(msg, "you see: key.") || over {
			t.Errorf("%q: got %q, over=%v", cmd, msg, over)
		}
		if g.Turns != turns+1 {
			t.Errorf("%q should cost one turn, cost %d", cmd, g.Turns-turns)
		}
		if g.carried("torch") == nil {
			t.Errorf("%q should not use up the torch", cmd)
		}
		if !strings.Contains(g.Look(), "This is Room C.") {
			t.Errorf("%q should reveal the description, got %q", cmd, g.Look())
		}
		if msg, _ := g.HandleCommand("e"); msg != "You took the key." {
			t.Errorf("after %q, taking the key: got %q", cmd, msg)
		}
	}
}

func TestUseTorch_EmptyDarkRoom(t *testing.T) {
	g := inDarkRoom(true)
	g.Player.Location.Items = nil
	if msg, _ := g.HandleCommand("use torch"); !strings.Contains(msg, "nothing here") || g.Player.Location.Dark {
		t.Errorf("got %q, dark=%v", msg, g.Player.Location.Dark)
	}
}

func TestDrop_RefusedInTheDark(t *testing.T) {
	g := inDarkRoom(true)
	turns := g.Turns
	msg, _ := g.HandleCommand("drop torch")
	if !strings.Contains(msg, "in the dark") || g.carried("torch") == nil || g.Turns != turns {
		t.Errorf("dropping the torch in the dark must be refused, got %q", msg)
	}
	g.HandleCommand("use torch")
	if msg, _ = g.HandleCommand("drop torch"); msg != "You dropped the torch." {
		t.Errorf("dropping in a lit room should work, got %q", msg)
	}
}

func TestUse_CostsNoTurnWhenNothingHappens(t *testing.T) {
	g := createSimpleLayout()
	g.Player.Inventory = []*world.Item{{Name: "torch"}, {Name: "sword"}, {Name: "spoon"}, {Name: "key"}}
	for cmd, want := range map[string]string{
		"use":       "What do you want to use?",
		"use lamp":  "You don't have a lamp.",
		"use torch": "already see",
		"use sword": "swing the sword",
		"use spoon": "can't think of a use for the spoon",
		"use key":   "nothing to unlock",
		"u":         "nothing to unlock",
	} {
		if msg, over := g.HandleCommand(cmd); !strings.Contains(msg, want) || over {
			t.Errorf("%q: got %q, want it to contain %q", cmd, msg, want)
		}
	}
	if g.Turns != 0 {
		t.Errorf("no turn should be used, got %d", g.Turns)
	}
}

func TestU_InTheDarkWithoutTorch(t *testing.T) {
	g := inDarkRoom(false)
	if msg, _ := g.HandleCommand("u"); msg != "You don't have a torch." || !g.Player.Location.Dark {
		t.Errorf("got %q, dark=%v", msg, g.Player.Location.Dark)
	}
}

func TestUseKey_WinsAtTheTreasureDoor(t *testing.T) {
	g := createLayoutWithWinCondition()
	g.Player.Inventory = []*world.Item{{Name: "key"}}
	if _, over := g.HandleCommand("use key"); !over || !g.IsWon {
		t.Error("use key at the treasure door should win the game")
	}
}
