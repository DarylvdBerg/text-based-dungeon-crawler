package newGame

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	model "github.com/DarylvdBerg/text-based-dungeon-crawler/system"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/ui/layout"
)

type Model struct {
	slot   *model.Slot
	system model.System
}

func NewScreen(system model.System) tea.Model {
	return Model{}
}

func (m Model) Layout() layout.Layout {
	return layout.Layout{H: lipgloss.Center, V: lipgloss.Center}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m Model) View() tea.View {
	return tea.NewView("")
}
