package game

import (
	"strings"
	"text-adventure-v2/world"
)

const tooDarkMsg = "It is too dark to see anything here."

// VisibleItems returns the items the player can see in the current room. A dark room shows none.
func (g *Game) VisibleItems() []*world.Item {
	if g.Player.Location.Dark {
		return nil
	}
	return g.Player.Location.Items
}

// Use applies an item the player is carrying to the current room. Like Unlock, it returns the
// message, whether a turn was used, and whether the game is over.
func (g *Game) Use(itemName string) (string, bool, bool) {
	if itemName == "" {
		return "What do you want to use?", false, false
	}
	item := g.carried(itemName)
	if item == nil {
		return "You don't have a " + itemName + ".", false, false
	}

	switch item.Name {
	case "key":
		return g.Unlock()
	case "torch":
		return g.lightRoom()
	case "sword":
		return "You swing the sword. The air is unharmed.", false, false
	default:
		return "You can't think of a use for the " + item.Name + " here.", false, false
	}
}

// lightRoom lights a dark room for good. The player keeps the torch.
func (g *Game) lightRoom() (string, bool, bool) {
	room := g.Player.Location
	if !room.Dark {
		return "You can already see well enough here.", false, false
	}
	room.Dark = false
	if len(room.Items) == 0 {
		return "You light the torch. The darkness falls back, but there is nothing here.", true, false
	}
	names := make([]string, len(room.Items))
	for i, item := range room.Items {
		names[i] = item.Name
	}
	return "You light the torch. The darkness falls back and you see: " + strings.Join(names, ", ") + ".", true, false
}

// carried returns the named item from the inventory, or nil if the player does not have it.
func (g *Game) carried(itemName string) *world.Item {
	for _, item := range g.Player.Inventory {
		if strings.EqualFold(item.Name, itemName) {
			return item
		}
	}
	return nil
}
