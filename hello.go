package main

import (
	"fmt"
	"math/rand"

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
			moves := []string{"rock", "paper", "scissors"}
			m.computer = moves[rand.Intn(3)]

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
			moves := []string{"rock", "paper", "scissors"}
			m.computer = moves[rand.Intn(3)]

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
			moves := []string{"rock", "paper", "scissors"}
			m.computer = moves[rand.Intn(3)]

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
	title := `  
 ______              __         ______                              _______        __                              _______ _______ __ 
|   __ \.-----.----.|  |--.    |   __ \.---.-.-----.-----.----.    |     __|.----.|__|.-----.-----.-----.----.    |     __|       |  |
|      <|  _  |  __||    <     |    __/|  _  |  _  |  -__|   _|    |__     ||  __||  ||__ --|__ --|  _  |   _|    |    |  |   -   |__|
|___|__||_____|____||__|__|    |___|   |___._|   __|_____|__|      |_______||____||__||_____|_____|_____|__|      |_______|_______|__|
                                             |__|                                                                                     
	`

	return tea.NewView(
		title + "\n\n" +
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
