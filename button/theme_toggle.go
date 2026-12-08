package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThemeToggleOptions tune a ThemeToggle.
type ThemeToggleOptions struct {
	Label string
}

// ThemeToggle swaps sun and moon with a turn.
func ThemeToggle(dark *bool, o ThemeToggleOptions) ui.Element {
	c := ui.Current()
	if dark == nil {
		panic("button: ThemeToggle needs state")
	}
	if o.Label == "" {
		o.Label = "Toggle theme"
	}
	t := ui.Untrack(c.Theme)
	on := ptrBool(dark)
	turn := ui.AnimateTo(func() float32 { return 180 * unit(on.Get()) }, ui.Snappy)
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10)))).
		Checked(func() bool { return on.Get() })
	root.Children(func() {
		ui.Icon(func() *ui.SVG {
			if on.Get() {
				return icon.Must("sun")
			}
			return icon.Must("moon")
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return turn.Get() })).ContentTransition(ui.ContentTransition{})
	})
	root.OnClick(func() {
		togglePtr(on, dark)
		sound.Play(sound.Toggle)
		kit.Log("ThemeToggle", "toggled", "dark", on.Get())
	})
	return root
}
