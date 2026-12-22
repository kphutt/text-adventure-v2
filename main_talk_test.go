package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"text-adventure-v2/world"
)

// TestTypingTalk checks that no letter of "talk" is swallowed as an instant key.
func TestTypingTalk(t *testing.T) {
	m := initialModel()
	m.game.Player.Location.NPC = &world.NPC{Name: "old hermit", Intro: "A hermit sits here.", Greeting: "Hello."}
	if !strings.Contains(m.View().Content, "Type talk to speak.") {
		t.Error("the room should show who is here and how to speak to them")
	}
	for _, r := range "talk" {
		next, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = next.(model)
	}
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(model)
	if len(m.messages) != 1 || !strings.Contains(m.messages[0], "Hello.") {
		t.Errorf("want one message from the hermit, got %q", m.messages)
	}
}
