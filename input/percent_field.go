package input

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PercentField is a percent suffix clamped from zero to 100.
func PercentField(label string, value *float64) ui.Element {
	c := ui.Current()
	if value == nil || !finite(*value) {
		panic("input: PercentField needs a finite value")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	text := ui.Local(root, "text", func() string { return strconv.FormatFloat(*value, 'f', -1, 64) })
	step := ui.Local(root, "step", func() int { return 0 })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInputBase(text).Style(s.Grow(1), s.Padding(t.Space(2), 0, t.Space(2), t.Space(3))).Label(label)
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyUp {
					*step = 1
					return true
				}
				if k.Key == ui.KeyDown {
					*step = -1
					return true
				}
				return false
			})
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if in.Changed() {
				parsed, err := strconv.ParseFloat(strings.TrimSpace(*text), 64)
				if err == nil && finite(parsed) {
					next := min(100, max(0, parsed))
					if next != *value {
						*value = next
						root.SetChanged()
						sound.Play(sound.Tick)
					}
				}
			}
			if *step != 0 {
				next := min(100, max(0, *value+float64(*step)))
				*step = 0
				if next != *value {
					*value = next
					*text = strconv.FormatFloat(*value, 'f', -1, 64)
					root.SetChanged()
					sound.Play(sound.Tick)
				}
			}
			if !in.Focused() {
				formatted := strconv.FormatFloat(*value, 'f', -1, 64)
				if *text != formatted {
					*text = formatted
				}
			}
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted("%").Style(s.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
		})
	})
}
