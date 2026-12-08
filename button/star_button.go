package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarButtonOptions tune a StarButton.
type StarButtonOptions struct {
	Label string
}

// StarButton fills and spins a star when toggled.
func StarButton(on *bool, o StarButtonOptions) ui.Element {
	c := ui.Current()
	if on == nil {
		panic("button: StarButton needs state")
	}
	if o.Label == "" {
		o.Label = "Star"
	}
	t := ui.Untrack(c.Theme)
	state := ptrBool(on)
	spin := ui.AnimateTo(func() float32 { return 180 * unit(state.Get()) }, ui.Snappy)
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface)))
	root.Checked(func() bool { return state.Get() })
	root.Children(func() {
		star := ui.Icon(func() *ui.SVG {
			if state.Get() {
				return icon.Filled("star")
			}
			return icon.Must("star")
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return spin.Get() })).ContentTransition(ui.ContentTransition{})
		// The gold follows the state: a style added where the body ran would
		// keep the color of the moment the star was made.
		star.Style(s.Dynamic(func() s.Attr {
			if state.Get() {
				return s.TextColor(s.Palette.Warning)
			}
			return s.Of()
		}))
	})
	root.OnClick(func() {
		togglePtr(state, on)
		sound.Play(sound.Toggle)
		kit.Log("StarButton", "toggled", "on", state.Get())
	})
	return root
}
