package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	choice        string
	computer      string
	result        string
	playerScore   int
	computerScore int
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

			if m.computer == "rock" {
				m.result = "tie"
			}
			if m.computer == "paper" {
				m.result = "lose"
				m.computerScore++
			}
			if m.computer == "scissors" {
				m.result = "win"
				m.playerScore++
			}
		}
		if msg.String() == "p" {
			m.choice = "paper"

			if m.computer == "rock" {
				m.result = "win"
				m.playerScore++
			}
			if m.computer == "paper" {
				m.result = "tie"
			}
			if m.computer == "scissors" {
				m.result = "lose"
				m.computerScore++
			}

		}
		if msg.String() == "s" {
			m.choice = "scissors"

			if m.computer == "rock" {
				m.result = "lose"
				m.computerScore++
			}
			if m.computer == "paper" {
				m.result = "win"
				m.playerScore++
			}
			if m.computer == "scissors" {
				m.result = "tie"
			}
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
			"result: " + m.result + "\n" +
			fmt.Sprintf("score: you %d - computer %d", m.playerScore, m.computerScore),
	)
}

func main() {
	tea.NewProgram(model{computer: "rock"}).Run()
}
