package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
)

// The Model

type model struct {
	choices  []string         // items on the to-do list
	cursor   int              // which to-do list item our cursor is pionting at
	selected map[int]struct{} // which to-do items are selected
}

// Initialization

/*
- Init can return a Cmd that could perform some initialization I/O
*/
func initialModel() model {
	return model{
		choices: []string{"Buy Carrots", "Buy celery"},
		// which choiceds are selected. the map is used as a mathematical set.
		// The keys refert to the indices of the `choices` slice ^
		selected: make(map[int]struct{}),
	}
}

// Initial state

func (m model) Init() tea.Cmd {
	return nil
}

// Update Method
/*

- called when "things happen"
- look at what has happened and return an updated model in response
- can also return a Cmd to make more things happen.
*/

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// What's this?
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		// The "up" and "k" keys move the cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", "space":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		}
	}
	// Return the updated model to the Bubble Tea runtime for processing
	// Note that we're not returning a command
	return m, nil
}

// The View method
/*
- We look at the model in its current state and use it to build a `tea.View`.
- declares our UI content and, optionally, terminal features like alt screen mode (what's this?) ...
*/
func (m model) View() tea.View {
	s := "What should we buy at the market?\n\n"

	for i, choice := range m.choices {
		// is the cursor pointing at this choice?
		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor !
		}

		// Is this choice selected?
		checked := " " // not selected
		if _, ok := m.selected[i]; ok {
			checked = "x" // selected!
		}

		// Render the row
		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}
	// The footer
	s += "\nPress q to quit.\n"
	return tea.NewView(s)
}

var style = lipgloss.NewStyle().
	Bold(true).
	Italic(true).
	Faint(true).
	Blink(true).
	Strikethrough(true).
	Underline(true).
	Reverse(true)

// All together now
func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("ERRROOOOORRRR: %v", err)
		os.Exit(1)
	}
}
