package overlay

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InfoPopover is an "i" button opening a short text.
func InfoPopover(label, text string, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || text == "" || open == nil {
		panic(fmt.Sprintf("overlay: InfoPopover %q needs text and open", label))
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(*open || b.Hovered())) }, ui.Snappy).Get)).Children(func() {
			// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(*open)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(icon.Must("info")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(*open)) }, ui.Snappy).Get))
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*open = !*open
			root.SetChanged()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(b, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1.5), 0, 0, 0)).Style(s.MaxWidth(t.Space(64))).Style(s.Padding(t.Space(3))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			ui.Text(text)
		}).Dismissed() {
			root.SetChanged()
		}
	})
	if opened, _ := moved(root, *open, "InfoPopover"); opened {
		sound.Play(sound.Open)
	}
	return root
}
