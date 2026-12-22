package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"text-adventure-v2/world"
)

const winBoxPrompt = "Press any key to exit."

// typeKeys sends each character as a key press, with '\n' as Enter. It returns the model and
// whether the last key asked the program to quit.
func typeKeys(m model, keys string) (model, bool) {
	var cmd tea.Cmd
	for _, r := range keys {
		msg := tea.KeyPressMsg{Code: r, Text: string(r)}
		if r == '\n' {
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		}
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(model)
	}
	if cmd == nil {
		return m, false
	}
	_, quit := cmd().(tea.QuitMsg)
	return m, quit
}

func TestQuitSkipsWinBox(t *testing.T) {
	// The leading space keeps "q" from firing as an instant key, so "quit" is typed in full.
	for name, keys := range map[string]string{"q key": "q", "typed quit": " quit\n"} {
		t.Run(name, func(t *testing.T) {
			m, quit := typeKeys(initialModel(), keys)
			if !quit {
				t.Error("the game should close at once")
			}
			if strings.Contains(m.View().Content, winBoxPrompt) {
				t.Error("quitting should not show the win box")
			}
		})
	}

	t.Run("a real win still shows the box", func(t *testing.T) {
		m := initialModel()
		for _, room := range m.game.AllRooms {
			for _, exit := range room.Exits {
				if exit.Locked {
					m.game.Player.Location = room
				}
			}
		}
		m.game.Player.Inventory = []*world.Item{{Name: "key"}}

		m, quit := typeKeys(m, "u")
		if quit {
			t.Error("winning should wait for a key before closing")
		}
		if view := m.View().Content; !strings.Contains(view, winBoxPrompt) || !strings.Contains(view, "You win!") {
			t.Errorf("winning should show the win box, got:\n%s", view)
		}
		if _, quit = typeKeys(m, "x"); !quit {
			t.Error("any key should close the game after a win")
		}
	})
}
