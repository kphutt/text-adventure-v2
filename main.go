package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"text-adventure-v2/game"
	"text-adventure-v2/renderer"
)

var debugMode = flag.Bool("debug", false, "enable debug logging to debug.log")

var (
	hudStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))                                           // blue
	mapStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1).BorderForeground(lipgloss.Color("63")) // purple border
	helpStyle = lipgloss.NewStyle().Faint(true)
	lookStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))                                                                                                // soft white
	msgStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))                                                                                                // pink
	itemStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("220"))                                                                                     // gold
	winStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10")).Border(lipgloss.DoubleBorder()).Padding(1, 3).BorderForeground(lipgloss.Color("11")) // green + gold border
)

const helpText = "w,a,s,d: move | e: take | u: unlock | i: inventory | h: help | q: quit"
const maxLogLines = 5

type model struct {
	game      *game.Game
	textInput textinput.Model
	messages  []string
	won       bool
}

func initialModel() model {
	ti := textinput.New()
	ti.Prompt = "> "
	styles := textinput.DefaultDarkStyles()
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(lipgloss.Color("14")) // cyan prompt
	styles.Blurred.Prompt = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	ti.SetStyles(styles)
	ti.Focus()

	g := game.NewGame()

	if *debugMode {
		logStartupState(g)
	}

	return model{
		game:      g,
		textInput: ti,
	}
}

func logStartupState(g *game.Game) {
	names := make([]string, 0, len(g.AllRooms))
	for name := range g.AllRooms {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		room := g.AllRooms[name]
		var conns []string
		for dir, exit := range room.Exits {
			conns = append(conns, fmt.Sprintf("%s: %s", dir, exit.Room.Name))
		}
		sort.Strings(conns)
		log.Printf("[MAP] %s -> %s", name, strings.Join(conns, ", "))

		for _, item := range room.Items {
			log.Printf("[ITEM] %s in %s", item.Name, name)
		}

		for dir, exit := range room.Exits {
			if exit.Locked {
				log.Printf("[LOCK] %s -> %s (locked)", name, dir)
			}
		}
	}

	log.Printf("[START] %s", g.Player.Location.Name)
}

func (m model) Init() tea.Cmd {
	return nil
}

// handleCommand runs a command. It returns tea.Quit if the player quit, and nil otherwise: a win
// stays open so the player can read the win box.
func (m *model) handleCommand(command string) tea.Cmd {
	scoreBefore := m.game.Score()
	roomBefore := m.game.Player.Location.Name

	response, shouldExit := m.game.HandleCommand(command)

	if *debugMode {
		log.Printf("[CMD] t=%d room=%q cmd=%q", m.game.Turns, roomBefore, command)
		if response != "" {
			log.Printf("[RSP] %s", response)
		} else {
			log.Printf("[RSP] (empty — moved to %q)", m.game.Player.Location.Name)
		}
		if newScore := m.game.Score(); newScore != scoreBefore {
			log.Printf("[SCORE] %d -> %d", scoreBefore, newScore)
		}
	}

	if response != "" {
		m.messages = append(m.messages, response)
	}
	if m.game.IsWon {
		m.won = true
		if *debugMode {
			log.Printf("[WIN] Player won in %d turns with score %d", m.game.Turns, m.game.Score())
		}
		return nil
	}
	if shouldExit {
		return tea.Quit
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if m.won {
			return m, tea.Quit
		}

		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit

		case "enter":
			var cmd tea.Cmd
			if command := m.textInput.Value(); command != "" {
				cmd = m.handleCommand(command)
				m.textInput.Reset()
			}
			return m, cmd

		default:
			// Instant commands when input is empty
			if m.textInput.Value() == "" {
				key := msg.String()
				switch key {
				case "w", "a", "s", "d", "e", "i", "u", "h", "q":
					cmd := m.handleCommand(key)
					return m, cmd
				}
			}
		}
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) highlightItems(s string) string {
	for _, item := range m.game.Player.Location.Items {
		s = strings.ReplaceAll(s, item.Name, itemStyle.Render(item.Name))
	}
	for _, item := range m.game.Player.Inventory {
		s = strings.ReplaceAll(s, item.Name, itemStyle.Render(item.Name))
	}
	return s
}

func (m model) View() tea.View {
	var content string
	if m.won {
		lastMsg := ""
		if len(m.messages) > 0 {
			lastMsg = m.messages[len(m.messages)-1]
		}
		content = winStyle.Render(fmt.Sprintf(
			"%s\n\nTotal Turns: %d\nFinal Score: %d\n\nPress any key to exit.",
			lastMsg, m.game.Turns, m.game.Score(),
		))
	} else {
		mapView := renderer.MapView{
			AllRooms:            m.game.AllRooms,
			PlayerLocation:      m.game.Player.Location,
			CurrentLocationName: m.game.Player.Location.Name,
			TurnsTaken:          m.game.Turns,
			Score:               m.game.Score(),
			VisitedRooms:        m.game.VisitedRooms,
		}

		hudStr := hudStyle.Render(renderer.RenderHUD(mapView))
		mapStr := mapStyle.Render(renderer.RenderMap(mapView))
		lookStr := lookStyle.Render(m.highlightItems(m.game.Look()))
		// Show last N messages as a scrolling log
		start := 0
		if len(m.messages) > maxLogLines {
			start = len(m.messages) - maxLogLines
		}
		logLines := make([]string, 0, maxLogLines)
		for _, line := range m.messages[start:] {
			logLines = append(logLines, m.highlightItems(line))
		}
		msgStr := msgStyle.Render(strings.Join(logLines, "\n"))
		inputStr := m.textInput.View()

		helpStr := helpStyle.Render(helpText)

		content = lipgloss.JoinVertical(lipgloss.Left, hudStr, helpStr, mapStr, lookStr, msgStr, inputStr)
	}

	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func main() {
	flag.Parse()
	if *debugMode {
		// Truncate before opening — tea.LogToFile appends, but we want a fresh log each run
		os.Truncate("debug.log", 0)
		f, err := tea.LogToFile("debug.log", "")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating debug log: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
	}
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
