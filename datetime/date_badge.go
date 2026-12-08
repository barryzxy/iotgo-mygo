package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateBadge shows month over day on a leaf that flips.
func DateBadge(day time.Time) ui.Element {
	c := ui.Current()
	if day.IsZero() {
		panic("datetime: DateBadge needs a day")
	}
	t := ui.Untrack(c.Theme)
	loc := locale()
	w, h := t.Space(14), t.Space(16)
	root := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.NoShrink(true)).Role(ui.RoleText).
		Label(i18n.FormatDate(loc, day, i18n.DateOptions{Skeleton: "yMMMd"}))
	return root.Children(func() {
		y, m, d := day.Date()
		leaf := ui.Column().Key(y*10000+int(m)*100+d).Style(s.Width(w), s.Height(h)).Style(s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: kit.Shade(0.12)}), s.Overflow(s.Clip)).Style(s.Origin(0.5, 0))
		k := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 320 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		// 翻面从贴着顶边的 -90° 立起来，透视让它看起来像转轴而非压扁。
		leaf.Style(s.RotateX(func() float32 { return -90 * (1 - k.Get()) }), s.Perspective(t.Space(100))).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Padding(t.Space(0.5)), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).Children(func() {
				ui.Text(i18n.Months(loc, i18n.Abbreviated, true)[m-1]).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
			})
			ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				kit.Numeric(i18n.FormatDate(loc, day, i18n.DateOptions{Skeleton: "d"})).Style(s.FontSize(t.Rem(1.75)), s.FontWeight(s.Bold))
			})
		})
	})
}
