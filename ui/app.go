package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/ui/layout"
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

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	var cmd tea.Cmd
	m.Screen, cmd = m.Screen.Update(msg)
	return m, cmd
}

func (m Model) View() tea.View {
	if m.width == 0 {
		return tea.NewView("")
	}

	view := m.Screen.View()
	l := layout.Layout{H: lipgloss.NBSP, V: lipgloss.NBSP}

	if p, ok := m.Screen.(layout.Position); ok {
		l = p.Layout()
	}

	view.Content = lipgloss.Place(m.width, m.height, l.H, l.V, view.Content)
	view.Content = BaseStyle.Render(view.Content)
	return view
}
