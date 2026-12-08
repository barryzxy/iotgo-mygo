package finance

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardControlsOptions word the card; notes sit under each switch.
type CardControlsOptions struct{ Title, Freeze, FreezeNote, Online, OnlineNote, Limit, Frozen string }

// CardControls switches freeze and online, sets a limit; cue Toggle.
func CardControls(frozen, online *bool, limit *float64, currency string, o CardControlsOptions) ui.Element {
	c := ui.Current()
	if frozen == nil || online == nil || limit == nil || *limit < 0 || *limit > 10000 || !finite(*limit) || currency == "" {
		panic("finance: CardControls needs states, a 0–10000 limit and a currency")
	}
	def(&o.Title, "Card controls")
	def(&o.Freeze, "Freeze card")
	def(&o.FreezeNote, "Block all new payments")
	def(&o.Online, "Online payments")
	def(&o.OnlineNote, "Allow web and in-app purchases")
	def(&o.Limit, "Spending limit")
	def(&o.Frozen, "Frozen")
	t := ui.Untrack(c.Theme)
	// 三个宿主状态各映一条信号：开关、滑块与卡头的章都读信号，改动当场落在画面上，
	// 再由 Watch 抄回宿主的字段。
	frozenSig, onlineSig, limitSig := ptrBool(frozen), ptrBool(online), ptrFloat64(limit)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("credit-card", o.Title, func() {
			ui.Show(frozenSig.Get, func() {
				kit.Arrive(kit.Chip(o.Frozen, s.Palette.Accent), s.Transform{Scale: 0.8}, 0)
			})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i, item := range []struct {
				name, note, glyph string
				value             *ui.Signal[bool]
			}{{o.Freeze, o.FreezeNote, "snowflake", frozenSig}, {o.Online, o.OnlineNote, "globe", onlineSig}} {
				row := kit.Press(ui.ButtonBase().Label(item.name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(item.value.Get)).Key(i)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get())) }, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					tile(item.glyph, palette(t, i))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(item.name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						kit.Muted(item.note).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
					})
					toggle(item.value.Get)
				})
				row.OnClick(func() {
					item.value.Set(!item.value.Peek())
					sound.Play(sound.Toggle)
					kit.Log("CardControls", "toggled", "control", i, "value", item.value.Peek())
				})
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2))).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					tile("gauge", palette(t, 2))
					ui.Text(o.Limit).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					ui.Dynamic(func() {
						money(limitSig.Get(), currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
					})
				})
				slider := ui.Slider(limitSig, 0, 10000).Label(o.Limit).Style(s.Width(s.Fill))
				kit.Change(slider, sound.Tick, func() {
					kit.Log("CardControls", "limit", "value", limitSig.Get())
				})
			})
		})
	})
	return root
}

// toggle draws a switch track whose knob slides.
func toggle(on func() bool) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	track := ui.Box().Style(s.Width(t.Space(9)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Radius(999))
	track.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
	// 旋钮位置跟着信号补间：拨一下滑过去，画面自己刷新，不必重装配这一行。
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		d := r.H - t.Space(1)
		p.Fill(ui.Rect{X: r.X + t.Space(0.5) + (r.W-d-t.Space(1))*x.Get(), Y: r.Y + t.Space(0.5), W: d, H: d}, s.Palette.Background, 999)
	}))
}
