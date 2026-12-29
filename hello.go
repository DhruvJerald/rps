package main

import (
	tea "charm.land/bubbletea/v2"
)

type model struct{}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "q" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	return tea.NewView(
		"ROCK, PAPER, SCISSORS GO!\n\n" +
			"r - rock\n" +
			"p - paper\n" +
			"s - scissors\n\n" +
			"Enter your choice:\n" +
			"q - quit",
	)
}

func main() {
	tea.NewProgram(model{}).Run()
}
