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
	// Label names the action.
	Label string
}

// ExpandButton turns its chevron one hundred eighty degrees.
func ExpandButton(expanded *bool, o ExpandButtonOptions) ui.Element {
	c := ui.Current()
	if expanded == nil {
		panic("button: ExpandButton needs state")
	}
	if o.Label == "" {
		o.Label = "Expand"
	}
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).
		Expanded(*expanded))
	root.Children(func() {
		chevron := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		chevron.Style(s.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(*expanded) }, ui.Snappy).Get))
	})
	// TODO(mygo 1.0): this handler changes *expanded, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*expanded = !*expanded
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("ExpandButton", "toggled", "expanded", *expanded)
	})
	return root
}
