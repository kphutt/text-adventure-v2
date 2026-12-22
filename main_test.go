package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"text-adventure-v2/world"
)

// press sends keys to the running model, one key press per character, as a terminal does.
func press(m model, keys string) model {
	for _, r := range keys {
		msg := tea.KeyPressMsg{Code: r, Text: string(r)}
		if r == '\n' {
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		}
		next, _ := m.Update(msg)
		m = next.(model)
	}
	return m
}

// TestSpaceStartsATypedCommand covers commands whose first letter is an instant key: without the
// space, the "u" of "use torch" would run on its own.
func TestSpaceStartsATypedCommand(t *testing.T) {
	m := initialModel()
	room := m.game.Player.Location
	room.Dark = true
	room.Items = []*world.Item{{Name: "gem"}}
	m.game.Player.Inventory = []*world.Item{{Name: "torch"}}

	if view := m.View().Content; !strings.Contains(view, "pitch dark") || strings.Contains(view, "gem") {
		t.Errorf("the dark room should hide the gem, got:\n%s", view)
	}
	m = press(m, " use torch\n")
	if len(m.messages) != 1 || !strings.Contains(m.messages[0], "you see: gem") {
		t.Errorf("want one message about lighting the room, got %q", m.messages)
	}
	if m = press(m, "e"); !strings.Contains(m.messages[len(m.messages)-1], "You took the gem.") {
		t.Errorf("instant keys should work again after a typed command, got %q", m.messages)
	}
}
