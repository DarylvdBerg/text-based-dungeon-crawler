package newGame

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	model "github.com/DarylvdBerg/text-based-dungeon-crawler/system"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/ui/layout"
)

type Section int

const (
	SectionUnknown    Section = iota
	SectionPlayerName         = 1
	SectionStats              = 2
)

type switchSectionMsg Section

type Model struct {
	slot    *model.Slot
	system  model.System
	section Section
}

func NewScreen(system model.System) tea.Model {
	return Model{section: SectionPlayerName}
}

func (m Model) Layout() layout.Layout {
	return layout.Layout{H: lipgloss.Center, V: lipgloss.Center}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	switch m.section {
	case SectionPlayerName:
		return tea.NewView("Player name view")
	case SectionStats:
		return tea.NewView("Player stats view")
	default:
		panic("unhandled default case")
	}
}
