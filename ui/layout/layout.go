package layout

import "charm.land/lipgloss/v2"

type Layout struct {
	H, V lipgloss.Position
}

type Position interface {
	Layout() Layout
}
