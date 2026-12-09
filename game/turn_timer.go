package game

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TurnTimerOptions word the timer; Warn defaults to 10 seconds.
type TurnTimerOptions struct {
	Turn, Over string
	Warn       time.Duration
}

// TurnTimer drains a ring; nearing deadline plays Warning once.
func TurnTimer(player string, deadline time.Time, total time.Duration, o TurnTimerOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(player) == "" || total < time.Second || o.Warn < 0 || o.Warn > total {
		panic(fmt.Sprintf("game: TurnTimer %q needs a player, a turn of a second or more and a warning within it", player))
	}
	def(&o.Turn, "%s's turn")
	def(&o.Over, "Time's up")
	if o.Warn == 0 {
		o.Warn = min(10*time.Second, total)
	}
	t := ui.Untrack(c.Theme)
	warnSecs := int64(o.Warn / time.Second)
	// 计时靠一个自续的 effect 对表：每次整秒到点就加一拍，
	// 需要随秒变化的那几支跟着这个信号重建。
	tick := ui.NewSignal(0)
	// 剩余秒数建好那一刻就算得出来；之后由 Watch 按拍改写，Effect 只管续下一拍。
	first, _ := countdown(deadline, c.Now())
	left := ui.NewSignal(first)
	ui.Effect(func() {
		tick.Get()
		secs, wait := countdown(deadline, c.Now())
		if secs == 0 {
			return
		}
		ui.OnCleanup(c.After(wait, func() { tick.Set(tick.Peek() + 1) }))
	})
	// 提示音要的是「刚踏进警戒区」那一格，所以比的是上一趟的秒数而不是一个 warned 标记：
	// warned 住在件自己造的信号里，宿主每重装配一轮它就被清一次，倒数到 10 秒以内时
	// 每轮都再响一声。kit.WhenMoved 交来的 was 是上一趟的读数，跨不过去的秒数自然只算
	// 一次；代价是「进页面时就已经在警戒区」不再补一声——那本来也不是刚发生的倒计时。
	// left 的改写同属「秒真的动了才要写」，装配那一趟 left 已按 first 播过种。
	kit.WhenMoved(func() int64 {
		tick.Get()
		secs, _ := countdown(deadline, c.Now())
		return secs
	}, func(secs, was int64) {
		left.Set(secs)
		if secs > 0 && secs <= warnSecs && was > warnSecs {
			sound.Play(sound.Warning)
			kit.Log("TurnTimer", "warned", "left", secs)
		}
	})
	hot := func() bool { return left.Get() > 0 && left.Get() <= warnSecs }
	// 圆弧与颜色在组件级建一次：重建分支会从目标值重新起跳，眼睛看着是硬跳。
	arc := ui.AnimateTo(func() float32 {
		return min(1, float32(float64(left.Get())/total.Seconds()))
	}, ui.Smooth)
	col := ui.AnimateColorTo(func() style.Color {
		switch {
		case left.Get() == 0:
			return t.Danger
		case hot():
			return t.Warning
		}
		return t.Success
	}, ui.Snappy)
	root := card().Style(style.Direction(style.Horizontal), style.Gap(t.Space(4)), style.Align(style.Center), style.Padding(t.Space(4))).Role(ui.RoleStatus).Label(fmt.Sprintf(o.Turn, player))
	root.Children(func() {
		size := t.Space(24)
		// 指针与心跳一起随告警状态重建：不告警时不该留一个永动的循环。
		ui.DynamicOn(hot, func(warn bool) {
			dial := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
			if warn {
				beat := ui.Loop(time.Second, ui.EaseInOut)
				dial.Style(style.ScaleX(func() float32 { return 1 + 0.06*beat.Get() }), style.ScaleY(func() float32 { return 1 + 0.06*beat.Get() }))
			}
			// 画布读两个动画值，值一动就要请一帧重画。
			ui.Effect(func() { arc.Get(); col.Get(); dial.Repaint() })
			dial.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				w := t.Space(2)
				cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
				p.StrokePath(ring(cx, cy, rr), w, style.Palette.SurfaceHover)
				if a := arc.Peek(); a > 0 {
					p.StrokePath(ring(cx, cy, rr).Trim(0, a), w, col.Peek())
				}
			}))
			dial.Children(func() {
				ui.DynamicOn(tick.Get, func(int) {
					n := kit.Numeric(clock(left.Peek())).Style(style.Font("monospace"), style.FontSize(t.Rem(1.05)), style.FontWeight(style.Bold), style.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					ink := ui.AnimateColorTo(func() style.Color {
						return t.Text.Mix(t.Danger, unit(left.Peek() == 0 || warn))
					}, ui.Snappy)
					n.Style(style.TextColor(ink.Get))
				})
			})
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1))).Children(func() {
			ui.Textf(o.Turn, player).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
			ui.DynamicOn(left.Get, func(int64) {
				if left.Peek() == 0 {
					kit.Arrive(kit.Chip(o.Over, style.Palette.Danger), style.Transform{Scale: 0.7}, 0).Key(true)
				} else {
					kit.Muted(clock(int64(total/time.Second))).Style(style.Font("monospace"), style.FontSize(t.Rem(0.72)), style.NoShrink(true)).Key(false)
				}
			})
		})
	})
	return root
}
