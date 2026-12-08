package finance

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitBillOptions word the card.
type SplitBillOptions struct{ Title, People, Each, Decrease, Increase string }

// SplitBill splits a total among people; cue Tick.
func SplitBill(total float64, people *int, currency string, o SplitBillOptions) ui.Element {
	c := ui.Current()
	if total < 0 || !finite(total) || people == nil || *people < 1 || *people > 100 || currency == "" {
		panic("finance: SplitBill has invalid data")
	}
	def(&o.Title, "Split the bill")
	def(&o.People, "People")
	def(&o.Each, "Per person")
	def(&o.Decrease, "Decrease")
	def(&o.Increase, "Increase")
	t := ui.Untrack(c.Theme)
	// 人数是宿主的状态：镜成信号，头像、计数与人均都跟着它重排，按钮的可用性也
	// 直接问信号，不必让整张卡再装配一轮。
	count := ptrInt(people)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("receipt", o.Title, func() { money(total, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
					kit.Muted(o.People).Style(s.FontSize(t.Rem(0.8)))
					ui.Row().Children(func() {
						ui.DynamicOn(count.Get, func(n int) {
							shown := min(n, 6)
							for i := range shown {
								face := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(palette(t, i).Mix(t.Background, 0.8)), s.TextColor(palette(t, i)), s.BorderWidth(2), s.BorderColor(s.Palette.
									Background)).Key(i)
								if i > 0 {
									face.Style(s.MarginStart(-t.Space(2)))
								}
								// 头像随人数进出：从 0.4 缩放进场、缩着退场，走过的路交给 ui.Animate。
								face.Style(s.Enter(s.Scale(0.4)), s.Exit(s.Scale(0.4)), ui.Animate(&ui.Transition{Animation: ui.Bouncy, Pose: true}))
								face.Children(func() {
									ui.Icon(icon.Must("user")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
								})
							}
							if n > shown {
								ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.MarginStart(-t.Space(2)), s.Background(s.Palette.
									SurfaceHover), s.BorderWidth(2), s.BorderColor(s.Palette.
									Background)).Children(func() {
									kit.Numeric("+"+strconv.Itoa(n-shown)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
										ContentTransition(ui.ContentTransition{Numeric: true})
								}).Key("more")
							}
						})
					})
				})
				ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
					Children(func() {
						for _, step := range []struct {
							name, glyph string
							delta       int
						}{{o.Decrease, "minus", -1}, {o.Increase, "plus", 1}} {
							b := kit.Press(ui.ButtonBase().Label(step.name).Tooltip(step.name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).
								Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(func() bool {
								next := count.Get() + step.delta
								return next < 1 || next > 100
							})
							bHot := kit.Hover(b)
							b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
							b.Children(func() {
								ui.Icon(icon.Must(step.glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
							})
							if step.delta < 0 {
								kit.Numeric(func() string { return strconv.Itoa(count.Get()) }).Style(s.FontWeight(s.Bold), s.MinWidth(t.Space(6)), s.TextAlign(s.Center)).
									ContentTransition(ui.ContentTransition{Numeric: true})
							}
							b.OnClick(func() {
								next := count.Peek() + step.delta
								if next < 1 || next > 100 {
									return
								}
								count.Set(next)
								sound.Play(sound.Tick)
								kit.Log("SplitBill", "people", "value", next)
							})
						}
					})
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.08))).
				Children(func() {
					ui.Text(o.Each).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					ui.Dynamic(func() {
						money(total/float64(count.Get()), currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.4)), s.TextColor(s.Palette.Accent), s.NoShrink(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
					})
				})
		})
	})
	return root
}
