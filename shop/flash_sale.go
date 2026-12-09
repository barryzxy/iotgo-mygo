package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlashSaleOptions word the banner; Hours, Minutes, Seconds name the tiles.
type FlashSaleOptions struct {
	Subtitle, Ended         string
	Hours, Minutes, Seconds string
}

// FlashSale is a sale banner counting down in rolling tiles.
func FlashSale(title string, ends time.Time, o FlashSaleOptions) ui.Element {
	c := ui.Current()
	if title == "" || ends.IsZero() {
		panic(fmt.Sprintf("shop: FlashSale %q needs a title and an end time", title))
	}
	def(&o.Ended, "Sale ended")
	def(&o.Hours, "hrs")
	def(&o.Minutes, "min")
	def(&o.Seconds, "sec")
	t := ui.Untrack(c.Theme)
	// 1.0 的视图只跑一次，倒计时靠“当前时间”信号驱动：沿用 display.CountdownTo 的
	// tick 递归——每跳把 clock 推进到 c.Now()，再 c.After 到下一个整点秒续订；到点即停跳并置 ended。
	// 计时器自己维护的状态：初拍就在装配期跑一次，写上走 OwnedWrite 报备。
	clock := ui.NewSignal(c.Now()).OwnedWrite()
	ended := ui.NewSignal(false).OwnedWrite()
	var cancel func()
	var tick func()
	tick = func() {
		n := c.Now()
		clock.Set(n)
		left := ends.Sub(n)
		if left <= 0 {
			ended.Set(true)
			return
		}
		// 等到下一个整秒再跳；不足一毫秒的余量补一毫秒，免得原地忙帧。
		wait := left
		if rem := time.Second - (time.Duration(n.Nanosecond()) % time.Second); rem > 0 && rem < wait {
			wait = rem + time.Millisecond
		}
		cancel = c.After(wait, tick)
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
		Danger), s.TextColor(s.Palette.
		AccentText)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0)
	root.Children(func() {
		ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.AccentText.Alpha(0.18))).
			Children(func() { ui.Icon(icon.Must("zap")).Style(s.Width(18), s.Height(18)) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.05)), s.Width(s.Fill), s.SingleLine(true))
			if o.Subtitle != "" {
				ui.Text(o.Subtitle).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.AccentText.Alpha(0.85)), s.Width(s.Fill))
			}
		})
		// 倒计时区随 clock/ended 信号重跑，tile 文本用 func 绑 clock.Get() 才会逐秒滚动。
		ui.Dynamic(func() {
			if ended.Get() {
				ui.Text(o.Ended).Style(s.FontWeight(s.Bold), s.NoShrink(true), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.Background(s.Palette.AccentText.Alpha(0.18)))
				return
			}
			n := clock.Get()
			// Whole seconds from Unix times: Sub saturates past 292 years.
			secs := ends.Unix() - n.Unix()
			if ends.Nanosecond() > n.Nanosecond() {
				secs++
			}
			parts := [3]int64{secs / 3600, secs / 60 % 60, secs % 60}
			units := [3]string{o.Hours, o.Minutes, o.Seconds}
			ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Start)).Children(func() {
				for i, v := range parts {
					if i > 0 {
						ui.Text(":").Style(s.FontWeight(s.Bold), s.Padding(t.Space(1), 0, 0, 0))
					}
					value := v
					ui.Column().Style(s.Gap(t.Space(0.5)), s.Align(s.Center)).Key(i).Children(func() {
						kit.Numeric(func() string { return fmt.Sprintf("%02d", value) }).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.05)), s.MinWidth(t.Space(9)), s.TextAlign(s.Center), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Space(1.5)), s.Background(s.Palette.AccentText.Alpha(0.18))).
							ContentTransition(ui.ContentTransition{Numeric: true})
						ui.Text(units[i]).Style(s.FontSize(t.Rem(0.65)), s.TextColor(s.Palette.AccentText.Alpha(0.85)), s.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}
