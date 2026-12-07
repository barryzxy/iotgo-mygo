package navigation

import (
	"fmt"

	s "github.com/egoist/mygo/style"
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
func underlined(tab ui.Element, name string, on bool, id uint64, extra func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	fg := s.Palette.TextMuted
	if on || tab.Hovered() {
		fg = s.Palette.Text
	}
	return tab.Style(s.Padding(t.Space(2), t.Space(3), 0, t.Space(3))).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Stretch)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.SingleLine(true))
				if extra != nil {
					extra()
				}
			})
			line := ui.Box().Style(s.Height(2), s.Radius(999))
			if on {
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				line.Style(s.Background(s.Palette.Accent)).Transition(glide(id))
			}
		})
	})
}
