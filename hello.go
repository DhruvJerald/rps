package main

import (
	tea "charm.land/bubbletea/v2"
)

type model struct {
	choice   string
	computer string
	result   string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "q" {
			return m, tea.Quit
		}
		if msg.String() == "r" {
			m.choice = "rock"
			m.result = "tie"
		}
		if msg.String() == "p" {
			m.choice = "paper"
			m.result = "you win"
		}
		if msg.String() == "s" {
			m.choice = "scissors"
			m.result = "you lose"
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
			"q - quit\n\n" +
			"you chose: " + m.choice + "\n" +
			"computer chose: " + m.computer + "\n" +
			"result: " + m.result,
	)
}

func main() {
	tea.NewProgram(model{computer: "rock"}).Run()
}
