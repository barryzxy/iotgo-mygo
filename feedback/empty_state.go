package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// state is a centered icon, title, text and optional action.
func state(svg *ui.SVG, tint s.Color, title, text, action string, primary bool, glyph func(ui.Element)) (root, act ui.Element) {
	c := ui.Current()
	if title == "" {
		panic("feedback: a state needs a title")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .MaxWidth(t.Space(100)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.AlignSelf(s.Center), s.MaxWidth(t.Space(100)), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6))).Role(ui.RoleStatus).Label(title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Background(tint.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		disc := ui.Box().Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(tint.Alpha(0.12)), s.TextColor(tint), s.Margin(0, 0, t.Space(1), 0))
		disc.Children(func() {
			i := ui.Icon(svg).Style(s.Width(t.Space(6)), s.Height(t.Space(6)))
			if glyph != nil {
				glyph(i)
			}
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)), s.TextAlign(s.Center))
		if text != "" {
			kit.Muted(text).Style(s.TextAlign(s.Center))
		}
		if action != "" {
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			act = button(action, primary).Style(s.Margin(t.Space(2), 0, 0, 0))
		}
	})
	return root, act
}

// EmptyState is icon, title, text and action rising in.
func EmptyState(glyph, title, text, action string) (root, act ui.Element) {
	root, act = state(icon.Must(glyph), s.Palette.TextMuted, title, text, action, true, nil)
	kit.Click(act, sound.Tap, func() {
		if act.Valid() {
			kit.Log("EmptyState", "action")
		}
	})
	return root, act
}
