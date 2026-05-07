package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	mrglabExport "github.com/felipeospina21/mrglab/export"
	jirafExport "github.com/felipeospina21/jiraf/export"
	"github.com/felipeospina21/tuishell-hub/hub"
)

func main() {
	apps := []hub.AppEntry{
		{
			Name:     "mrglab",
			Desc:     "GitLab merge requests",
			NewModel: func() tea.Model { return mrglabExport.NewApp() },
		},
		{
			Name:     "jiraf",
			Desc:     "Jira issues",
			NewModel: func() tea.Model { return jirafExport.NewApp() },
		},
	}

	m := hub.New(apps)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
