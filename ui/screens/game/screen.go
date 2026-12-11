package game

import (
	tea "charm.land/bubbletea/v2"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/system/model"
)

type Model struct {
	slot   *model.Slot
	with   int
	height int
}

func NewScreen(slot *model.Slot) tea.Model {
	return Model{slot: slot}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m Model) View() tea.View {
	return tea.NewView(m.slot.Name)
}
