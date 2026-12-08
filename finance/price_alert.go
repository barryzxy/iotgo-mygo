package finance

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertDirection selects the alert threshold direction.
type AlertDirection uint8

// Alert directions.
const (
	Above AlertDirection = iota
	Below
)

// PriceAlertOptions word the alert; each takes a price.
type PriceAlertOptions struct{ Above, Below, Now, Triggered, Watching string }

// PriceAlert rings its bell when a price crosses; cue Notify.
func PriceAlert(direction AlertDirection, target, current float64, currency string, active *bool, o PriceAlertOptions) ui.Element {
	c := ui.Current()
	if direction > Below || target <= 0 || current < 0 || !finite(target) || !finite(current) || currency == "" || active == nil {
		panic(fmt.Sprintf("finance: PriceAlert needs a direction, a positive target and bound state, got %v", target))
	}
	def(&o.Above, "Price above %s")
	def(&o.Below, "Price below %s")
	def(&o.Now, "Now %s")
	def(&o.Triggered, "Price alert triggered")
	def(&o.Watching, "Watching")
	t := ui.Untrack(c.Theme)
	// 触没触发只看装配时这一对价格：1.0 的视图不重跑，价格变了得由调用方重挂这张卡。
	triggered := direction == Above && current >= target || direction == Below && current <= target
	near := current / target
	if direction == Below {
		near = 1
		if current > 0 {
			near = target / current
		}
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// 触发与否是这张卡出生时定下的，底色与铃的着色都是常量，不必绑信号。
	ink := t.Accent.Mix(t.Warning, unit(triggered))
	root.Style(s.Background(t.Background.Mix(s.Palette.Warning.Alpha(0.1), unit(triggered))))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			bell := ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.14)), s.TextColor(ink))
			bell.Children(func() {
				glyph := "bell"
				if triggered {
					glyph = "bell-ring"
				}
				ring := ui.Icon(icon.Must(glyph)).Style(s.Width(18), s.Height(18)).Key(triggered)
				if triggered {
					// 铃摇一下：一串关键帧给出角度，播完停住，之后不再索帧。
					swing := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 120 * time.Millisecond, Value: 18},
						{At: 240 * time.Millisecond, Value: -14}, {At: 360 * time.Millisecond, Value: 8}, {At: 480 * time.Millisecond, Value: 0}})
					ring.Style(s.Rotate(swing.Get))
				}
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				rule := o.Above
				if direction == Below {
					rule = o.Below
				}
				ui.Textf(rule, moneyText(target, currency)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill))
				kit.Muted(fmt.Sprintf(o.Now, moneyText(current, currency))).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
			})
			if triggered {
				kit.Arrive(kit.Chip(o.Triggered, s.Palette.Warning), s.Transform{Scale: 0.8}, 0).Key("fired")
			} else {
				kit.Chip(o.Watching, s.Palette.TextMuted).Key("watching")
			}
		})
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Surface))
		fill := ui.AnimateTo(func() float32 { return float32(min(1, near)) }, ui.Smooth)
		bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if k := fill.Get(); k > 0 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*k), H: r.H}, ink, 999)
			}
		}))
	})
	// 只在这一次挂载里响一声：*active 是宿主的闩，响了就合上，重挂不再重复。
	if triggered && !*active {
		*active = true
		ui.Effect(func() {
			sound.Play(sound.Notify)
			kit.Log("PriceAlert", "triggered")
		})
	}
	return root
}
