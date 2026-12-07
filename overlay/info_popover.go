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
		b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Size(t.Space(7), t.Space(7)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Expanded(*open)
		b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(*open || b.Hovered())), ui.Snappy)).Children(func() {
			// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(*open)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(icon.Must("info")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(*open)), ui.Snappy)))
		})
		if b.Clicked() {
			*open = !*open
			root.SetChanged()
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(b, open, func(panel ui.Element) {
			panel.Margin(t.Space(1.5), 0, 0, 0).MaxWidth(t.Space(64)).Padding(t.Space(3)).Radius(t.Radius).Background(s.Palette.Background).
				Border(1, s.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0.5, 0)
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
