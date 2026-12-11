package ui

import (
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	Screen tea.Model
	width  int
	height int
}

func (m Model) Init() tea.Cmd {
	return m.Screen.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			// TODO: This should show a "Are you sure pop up and save"
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.Screen, cmd = m.Screen.Update(msg)
	return m, cmd
}

func (m Model) View() tea.View {
	return m.Screen.View()
}
