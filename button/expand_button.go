package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExpandButtonOptions tune an ExpandButton.
type ExpandButtonOptions struct {
	Label string
}

// ExpandButton rotates a chevron with expanded state.
func ExpandButton(expanded *bool, o ExpandButtonOptions) ui.Element {
	c := ui.Current()
	if expanded == nil {
		panic("button: ExpandButton needs state")
	}
	if o.Label == "" {
		o.Label = "Expand"
	}
	t := ui.Untrack(c.Theme)
	on := ptrBool(expanded)
	turn := ui.AnimateTo(func() float32 { return 180 * unit(on.Get()) }, ui.Snappy)
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10)))).
		Expanded(func() bool { return on.Get() })
	root.Children(func() {
		ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return turn.Get() })).ContentTransition(ui.ContentTransition{})
	})
	root.OnClick(func() {
		togglePtr(on, expanded)
		sound.Play(sound.Toggle)
		kit.Log("ExpandButton", "toggled", "expanded", on.Get())
	})
	return root
}
