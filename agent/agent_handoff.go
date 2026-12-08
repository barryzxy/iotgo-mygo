package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AgentHandoff is an arrow between two agents with a note.
func AgentHandoff(from, to, note string, at time.Time) ui.Element {
	c := ui.Current()
	if from == "" || to == "" || at.IsZero() {
		panic(fmt.Sprintf("agent: AgentHandoff %q needs two agents and a time", from))
	}
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleStatus).Label(from + " → " + to)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	glyph := "arrow-right"
	// 方向是窗口属性，建件时读一次；字形随语言换边，不是每帧的事。
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		glyph = "arrow-left"
	}
	side := func(name string) {
		ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Width(t.Space(24)), s.NoShrink(true)).Children(func() {
			display.Avatar(name, nil)
			ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true))
		})
	}
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			side(from)
			track := ui.Box().Style(s.Grow(1), s.Height(t.Space(6)), s.Align(s.Center), s.Justify(s.Center))
			pass := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			pass.Play([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			track.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				y := r.Y + r.H/2
				p.Fill(ui.Rect{X: r.X, Y: y - 1, W: r.W, H: 2}, s.Palette.Border, 1)
				p.Fill(ui.Rect{X: r.X, Y: y - 1, W: r.W * pass.Get(), H: 2}, s.Palette.Accent, 1)
				p.RepaintNext()
			}))
			track.Children(func() {
				ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).
					Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			})
			side(to)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface)).Children(func() {
			if note != "" {
				ui.Text(note).Style(s.FontSize(t.Rem(0.9)))
			}
			kit.Muted(i18n.FormatDate(c.Region().Peek().FormatLocale(c.Locale()), at, i18n.DateOptions{Time: i18n.ShortStyle})).Style(s.FontSize(t.Rem(0.75)))
		})
	})
}
