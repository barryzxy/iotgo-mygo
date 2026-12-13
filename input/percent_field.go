package input

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PercentField 是percent suffix clamped from zero to 100。
func PercentField(label string, value *float64) ui.Element {
	c := ui.Current()
	if value == nil || !finite(*value) {
		panic("input: PercentField needs a finite value")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// 敲到 100 以上或干脆删空的那几个字得活着跨过宿主的重装配，否则这一格「删不动」（见 keepDraft）。
	keep := keepDraft(value, func() string { return strconv.FormatFloat(*value, 'f', -1, 64) })
	text := keep.text
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		row := ui.Row()
		row.Style(s.Width(s.Fill), s.Align(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		row.Children(func() {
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
				keep.note()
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
				keep.note()
			})
			in.OnFocus(func(on bool) {
				if on {
					return
				}
				formatted := strconv.FormatFloat(*value, 'f', -1, 64)
				if text.Peek() != formatted {
					text.Set(formatted)
				}
				keep.note()
			})
			kit.Muted("%").Style(s.Padding(t.Space(2), t.Space(3), t.Space(2), t.Space(1)))
		})
	})
}
