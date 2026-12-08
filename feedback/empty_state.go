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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.AlignSelf(s.Center), s.MaxWidth(t.Space(100)), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6))).Role(ui.RoleStatus).Label(title)
	kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		disc := ui.Box().Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(tint.Alpha(0.12)), s.TextColor(tint), s.Margin(0, 0, t.Space(1), 0))
		disc.Children(func() {
			i := ui.Icon(svg).Style(s.Width(t.Space(6)), s.Height(t.Space(6)))
			if glyph != nil {
				glyph(i)
			}
		})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)), s.TextAlign(s.Center))
		if text != "" {
			kit.Muted(text).Style(s.TextAlign(s.Center))
		}
		if action != "" {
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
