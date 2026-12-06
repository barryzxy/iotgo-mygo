package navigation

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// tabs checks a tab component's labels and active index.
func tabs(component, label string, names []string, active *int) {
	if label == "" || len(names) == 0 || active == nil || !valid(*active, len(names)) {
		panic(fmt.Sprintf("navigation: %s needs a label, tabs and an active index", component))
	}
}

// TabPlacement is which edge a bar runs along.
type TabPlacement uint8

const (
	// TabPlacementAuto keeps each bar's own edge.
	TabPlacementAuto TabPlacement = iota
	TabPlacementTop
	TabPlacementBottom
	TabPlacementLeft
	TabPlacementRight
)

// TabJustify spreads tabs across the bar's main axis.
type TabJustify uint8

const (
	// TabJustifyAuto keeps each bar's own spread.
	TabJustifyAuto TabJustify = iota
	TabJustifyStart
	TabJustifyCenter
	TabJustifyEnd
	TabJustifyBetween
	TabJustifyAround
	TabJustifyEvenly
	TabJustifyFill
)

// barAxis maps a placement onto the engine axis.
func barAxis(p TabPlacement, fallback tabAxis) tabAxis {
	switch p {
	case TabPlacementTop:
		return axisTop
	case TabPlacementBottom:
		return axisBottom
	case TabPlacementLeft:
		return axisLeft
	case TabPlacementRight:
		return axisRight
	default:
		return fallback
	}
}

// barJustify maps a justify onto the engine value.
func barJustify(j TabJustify, fallback tabJust) tabJust {
	switch j {
	case TabJustifyStart:
		return justifyStart
	case TabJustifyCenter:
		return justifyCenter
	case TabJustifyEnd:
		return justifyEnd
	case TabJustifyBetween:
		return justifyBetween
	case TabJustifyAround:
		return justifyAround
	case TabJustifyEvenly:
		return justifyEvenly
	case TabJustifyFill:
		return justifyFill
	default:
		return fallback
	}
}

// tabItems maps plain names onto bar items.
func tabItems(names []string) []TabItem {
	items := make([]TabItem, len(names))
	for i, name := range names {
		items[i] = TabItem{Label: name}
	}
	return items
}

// underlined styles one tab; extra, if set, follows the name.
func underlined(c *ui.Context, tab ui.Element, name string, on bool, id uint64, extra func()) ui.Element {
	t := c.Theme()
	fg := t.TextMuted
	if on || tab.Hovered() {
		fg = t.Text
	}
	return tab.Padding(t.Space(2), t.Space(3), 0, t.Space(3)).TextColor(tab.AnimateColor("fg", fg, ui.Snappy)).Children(func() {
		ui.Column(c).Gap(t.Space(1.5)).AlignItems(ui.Stretch).Children(func() {
			ui.Row(c).Gap(t.Space(1.5)).AlignItems(ui.Center).Children(func() {
				ui.Text(c, name).SingleLine()
				if extra != nil {
					extra()
				}
			})
			line := ui.Box(c).Height(2).Radius(999)
			if on {
				line.Background(t.Accent).Transition(glide(id))
			}
		})
	})
}
