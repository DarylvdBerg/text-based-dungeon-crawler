package slots

import (
	"fmt"
	"log/slog"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/system"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/system/core"
	gameModel "github.com/DarylvdBerg/text-based-dungeon-crawler/system/game"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/ui/layout"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/ui/screens/game"
	"github.com/DarylvdBerg/text-based-dungeon-crawler/ui/screens/newGame"
)

type Model struct {
	slots   []*model.Slot
	system  model.System
	loading bool
	cursor  int
	width   int
	height  int
}

type slotsLoadingMsg []*model.Slot

func NewScreen(system model.System) tea.Model {
	return Model{loading: true, system: system}
}

func (m Model) Layout() layout.Layout {
	return layout.Layout{H: lipgloss.Center, V: lipgloss.Center}
}

func (m Model) readSlots() []*model.Slot {
	slots := make([]*model.Slot, m.system.AvailableSlots())
	for i := range slots {
		slots[i] = core.ReadSave(i)
	}

	return slots
}

func (m Model) Init() tea.Cmd {
	return func() tea.Msg { return slotsLoadingMsg(m.readSlots()) }
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case slotsLoadingMsg:
		m.slots = msg
		m.loading = false
		return m, nil

	case tea.KeyPressMsg:

		// If data is loading we return as default.
		if m.loading {
			return m, nil
		}

		switch msg.String() {
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "j", "down":
			if m.cursor < len(m.slots)-1 {
				m.cursor++
			}
		case "enter":
			slog.Debug("Cursor", "index", m.cursor)
			selectedSlot := m.slots[m.cursor]
			if selectedSlot == nil {
				selectedSlot = &model.Slot{
					Name: "Game 1",
					Game: gameModel.Game{},
				}
				return newGame.NewScreen(m.system), nil
			}

			return game.NewScreen(selectedSlot), nil
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.loading {
		return tea.NewView("Loading save files...")
	}

	var s strings.Builder
	s.WriteString("Choose a save file\n\n")
	for i, slot := range m.slots {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		title := "Empty slot"
		if slot != nil {
			title = slot.Name
		}

		s.WriteString(fmt.Sprintf("%s %s \n", cursor, title))
	}
	return tea.NewView(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, s.String()))
}
