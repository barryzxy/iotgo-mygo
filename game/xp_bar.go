package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// XPBarOptions word the bar; XP takes earned and needed.
type XPBarOptions struct{ Level, XP, Up string }

// XPBar shows level progress; a new level plays Success.
func XPBar(level *int, xp *int64, need int64, o XPBarOptions) ui.Element {
	c := ui.Current()
	def(&o.Level, "Level %d")
	if level == nil || xp == nil {
		panic("game: XPBar needs a level and xp")
	}
	if *level < 1 || need <= 0 || *xp < 0 || *xp >= need {
		panic(fmt.Sprintf("game: XPBar %q needs a level of 1 or more and 0 <= xp < need", fmt.Sprintf(o.Level, *level)))
	}
	def(&o.XP, "%s / %s XP")
	def(&o.Up, "Level up!")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4))).Role(ui.RoleMeter).
		Label(fmt.Sprintf(o.Level, *level))
	// 等级与经验归宿主：信号跟着指针走，升级与否看信号的上一帧。
	lvl := hostLive(func() int { return *level })
	got := hostLive(func() int64 { return *xp })
	// "刚升级"住进信号：升级亮两秒，计时器到点自己熄掉。
	lit := ui.NewSignal(false)
	// 等级归宿主，装配那一趟 lvl 就带着它当前的级数：拿 ui.Watch 的零值比，任何高于 1 的
	// 等级都像「刚升上来」，宿主每重装配一轮就亮一次、响一声 Success。was 用 WhenMoved 交
	// 来的上一趟读数，降级仍旧不出声。
	kit.WhenMoved(lvl.Get, func(v, was int) {
		if v > was {
			lit.Set(true)
			sound.Play(sound.Success)
			kit.Log("XPBar", "levelled", "level", v)
		}
	})
	ui.Effect(func() {
		if !lit.Get() {
			return
		}
		ui.OnCleanup(c.After(2*time.Second, func() { lit.Set(false) }))
	})
	root.Children(func() {
		// 每升一级整块换新：徽章弹进来，进度条从空处长。
		ui.DynamicOn(lvl.Get, func(int) {
			level := lvl.Peek()
			badge := ui.Box().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.15)), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
				Warning), s.TextColor(t.Warning.Mix(t.Text, 0.3))).Key(level)
			kit.Arrive(badge, s.Transform{Scale: 0.5, Rotate: -30}, 0).Children(func() {
				kit.Numeric(fmt.Sprint(level)).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(9)), s.SingleLine(true))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Textf(o.Level, level).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
					up := kit.Chip(o.Up, s.Palette.Warning).Key("up")
					// 提示不重建：透明度跟着信号走，熄灭时才动起来。
					up.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return unit(lit.Get()) }, ui.Smooth)))
					// 经验是宿主随时会写的数：这一行跟着它重建。
					ui.DynamicOn(got.Get, func(int64) {
						kit.Muted(fmt.Sprintf(o.XP, number(got.Peek()), number(need))).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true))
					})
				})
				// Each level gets a fresh bar that grows from empty.
				liveMeter(func() float32 { return float32(float64(got.Get()) / float64(need)) }, s.Palette.Warning).Style(s.Height(t.Space(2.5))).Key(level)
			})
		})
	})
	return root
}
