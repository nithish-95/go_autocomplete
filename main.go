package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/nithish-95/go-autocomplete/models"
)

func main() {
	p := tea.NewProgram(models.NewModel())

	if _, err := p.Run(); err != nil {
		fmt.Printf("There is an error : %v", err)
	}
}
