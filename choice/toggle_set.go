package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToggleSet is joined toggles choosing several.
func ToggleSet(label string, items []string, selected *[]string) ui.Element {
	c := ui.Current()
	distinct(who("ToggleSet", label), items)
	subset(who("ToggleSet", label), items, selected)
	if label == "" {
		panic("choice: " + who("ToggleSet", label) + " needs a label")
	}
	t := c.Theme()
	raised := s.Palette.Background
	if t.Dark {
		raised = s.Palette.SurfacePressed
	}
	changed := false
	root := ui.ToggleGroup(func() {
		for _, item := range items {
			on := slices.Contains(*selected, item)
			b := ui.ToggleBase(&on).Label(item).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(t.Radius-t.Space(0.5))).Key(item)
			face := raised.Alpha(0)
			if on {
				face = raised
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: kit.Shade(0.12)}))
			}
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return face }, quick).Get))
			kit.Press(b).Children(func() { ui.Text(item).Style(s.SingleLine(true)) })
			if kit.Changed(b, sound.Toggle) {
				*selected = flip(*selected, item)
				changed = true
			}
		}
	}).Label(label).Style(s.AlignSelf(s.Start))
	if changed {
		root.SetChanged()
		kit.Log("ToggleSet", "toggled", "count", len(*selected))
	}
	return root
}
