package game

import (
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatPointsOptions word the panel; Raise and Lower take names.
type StatPointsOptions struct{ Title, Points, Raise, Lower string }

// StatPoints spends points, never below start values; cue Tick.
func StatPoints(stats *[]Stat, points *int, o StatPointsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Attributes")
	if stats == nil || points == nil || len(*stats) == 0 || *points < 0 {
		panic(fmt.Sprintf("game: StatPoints %q needs stats and points of at least 0", o.Title))
	}
	names := make([]string, len(*stats))
	top := 1
	for i, s := range *stats {
		if s.Value < 0 {
			panic(fmt.Sprintf("game: StatPoints %q value %d is negative", s.Name, s.Value))
		}
		names[i] = s.Name
		top = max(top, s.Value)
	}
	unique("StatPoints", names)
	def(&o.Points, "%d points")
	def(&o.Raise, "Raise %s")
	def(&o.Lower, "Lower %s")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleGroup)
	// 各项数值与剩余点数住进信号：药丸、量表、加减按钮都跟着它们走。
	floors := make([]int, len(*stats))
	vals := make([]int, len(*stats))
	for i, s := range *stats {
		floors[i], vals[i] = s.Value, s.Value
	}
	cur := ui.NewSignalFunc(vals, slices.Equal)
	pts := ui.NewSignal(*points)
	spend := func(i, delta int) {
		v := cur.Peek()
		// 点数归调用方所有：守卫一律问指针，别问信号里那份快照。
		if delta < 0 && (v[i] <= floors[i] || *points == math.MaxInt) {
			return
		}
		if delta > 0 && (*points <= 0 || v[i] == math.MaxInt) {
			return
		}
		v[i] += delta
		(*stats)[i].Value = v[i]
		cur.Set(slices.Clone(v))
		*points -= delta
		pts.Set(*points)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("StatPoints", "spent", "stat", i, "delta", delta, "left", *points)
	}
	root.Children(func() {
		kit.CardHead("swords", o.Title, func() {
			ui.DynamicOn(pts.Get, func(left int) {
				tone := style.Palette.TextMuted
				if left > 0 {
					tone = style.Palette.Warning
				}
				kit.Chip(fmt.Sprintf(o.Points, left), tone)
			})
		})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, s := range *stats {
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(1), 0)).Key(s.Name)
				kit.Stagger(list, row, i).Children(func() {
					// 一行只在它的值或点数变了时重建：量表跟着重涨一次。
					ui.DynamicOn(func() [2]int { return [2]int{cur.Get()[i], pts.Get()} }, func(st [2]int) {
						v, left := st[0], st[1]
						ui.Text(s.Name).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.Width(t.Space(22)), style.NoShrink(true), style.SingleLine(true))
						ui.Box().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
							meter(float32(v)/float32(top), t.Accent.Mix(t.Warning, unit(v > floors[i]))).Style(style.Height(t.Space(1.5)))
						})
						step := func(label, mark string, on bool, act func()) ui.Element {
							b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(7)), style.Height(t.Space(7))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.NoShrink(true), style.BorderWidth(1), style.BorderColor(style.Palette.
								Border)).Disabled(!on))
							bHot := kit.Hover(
								b)

							b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
							b.OnClick(act)
							return b.Children(func() { glyph(mark, 14) })
						}
						refund := v > floors[i] && left < math.MaxInt
						step(fmt.Sprintf(o.Lower, s.Name), "minus", refund, func() { spend(i, -1) })
						kit.Numeric(fmt.Sprint(v)).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Width(t.Space(8)), style.NoShrink(true), style.TextAlign(style.Center))
						step(fmt.Sprintf(o.Raise, s.Name), "plus", left > 0 && v < math.MaxInt, func() { spend(i, 1) })
					})
				})
			}
		})
	})
	return root
}
