package main

import (
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type tickMsg time.Time

func Tick() tea.Msg {
	return  tickMsg(time.Now())
}


type model struct{
	currentTime time.Time
}

func (m model) Init() tea.Cmd {

	return tea.Tick(time.Second, func (t time.Time) tea.Msg  {
		return tickMsg(t)
	})

}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg :
		m.currentTime =  time.Time(msg)	

		//start the timer so the clock keeps updating.
		return m, tea.Tick(time.Second, func (t time.Time) tea.Msg  {
			return  tickMsg(t)
		})

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	}
	return m, nil

}


func (m model) View() string {
	return fmt.Sprintf(`
🚀 DevDeck

Current Time: %s

Welcome to DevDeck!

Press q to quit.
`, m.currentTime.Format("15:04:05"))
}

func main() {
	m := model{
		currentTime: time.Now(),
	}
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error", err)
		os.Exit(1)
	}
}
