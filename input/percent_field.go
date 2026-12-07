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
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	text := ui.NewSignal(strconv.FormatFloat(*value, 'f', -1, 64))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row()
		row.Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sig_text := text
			in := ui.TextInputBase(sig_text)
			in.Style(s.Grow(1), s.Padding(t.Space(2), 0, t.Space(2), t.Space(3)))
			in.Label(label)
			nudge := func(dir int) {
				next := min(100, max(0, *value+float64(dir)))
				if next == *value {
					return
				}
				*value = next
				text.Set(strconv.FormatFloat(*value, 'f', -1, 64))
				root.SetChanged()
				sound.Play(sound.Tick)
			}
			in.OnTextKey(func(k ui.TextKey) bool {
				switch k.Key {
				case ui.KeyUp:
					nudge(1)
					return true
				case ui.KeyDown:
					nudge(-1)
					return true
				}
				return false
			})
			in.OnChange(func() {
				parsed, err := strconv.ParseFloat(strings.TrimSpace(text.Peek()), 64)
				if err == nil && finite(parsed) {
					next := min(100, max(0, parsed))
					if next != *value {
						*value = next
						root.SetChanged()
						sound.Play(sound.Tick)
					}
				}
			})
			in.OnFocus(func(on bool) {
				if on {
					return
				}
				formatted := strconv.FormatFloat(*value, 'f', -1, 64)
				if text.Peek() != formatted {
					text.Set(formatted)
				}
			})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted("%").Style(s.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
		})
	})
}
