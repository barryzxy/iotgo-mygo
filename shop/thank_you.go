package shop

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThankYouOptions word the card; Order takes the number.
type ThankYouOptions struct{ Title, Order, Note string }

// ThankYou confirms an order with check and confetti; cue Success.
func ThankYou(number string, o ThankYouOptions) ui.Element {
	c := ui.Current()
	if number == "" {
		panic("shop: ThankYou needs an order number")
	}
	def(&o.Title, "Thank you for your order")
	def(&o.Order, "Order %s")
	t := ui.Untrack(c.Theme)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(5), t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, style.Transform{Scale: 0.96}, 0)
	// 视图只跑一次，确认音在建立时播一次即可。
	sound.Play(sound.Success)
	kit.Log("ThankYou", "confirmed")
	// 礼花迸发用 ui.Keyframes 建一次即播：Draw 里读 .Get() 做逐帧铺开。
	burst := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 250 * time.Millisecond, Value: 0}, {At: 1100 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	inks := [...]style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, style.Palette.Danger}
	top, side := t.Space(5), t.Space(14)
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		v := burst.Get()
		if v <= 0 || v >= 1 {
			return
		}
		cx, cy := r.X+r.W/2, r.Y+top+side/2
		for i := range 16 {
			a := float64(i)*math.Pi/8 + 0.2
			d := side*0.6 + t.Space(18)*v*float32(1+i%3)/3
			s := t.Space(1.5) * (1 - v)
			x, y := cx+d*float32(math.Cos(a)), cy+d*float32(math.Sin(a))
			p.Fill(ui.Rect{X: x - s/2, Y: y - s/2, W: s, H: s}, inks[i%4].Alpha(1-v), 999)
		}
	}))
	root.Children(func() {
		// TODO(mygo 1.0): .Background(style.Palette.Success.Alpha(0.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		check := ui.Box().Style(style.Width(side), style.Height(side)).Style(style.Radius(999), style.Background(style.Palette.Success.Alpha(0.15)))
		kit.Arrive(check, style.Transform{Scale: 0.6}, 0)
		// 勾线描画用 ui.Keyframes 建一次即播：Draw 里读 .Get() 作为 Trim 终点。
		progress := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 150 * time.Millisecond, Value: 0}, {At: 550 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		check.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.MoveTo(r.X+r.W*0.3, r.Y+r.H*0.52).LineTo(r.X+r.W*0.45, r.Y+r.H*0.66).LineTo(r.X+r.W*0.7, r.Y+r.H*0.36)
			p.StrokePath(path.Trim(0, progress.Get()), t.Space(1), style.Palette.Success)
		}))
		// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.3)), style.TextAlign(style.Center), style.Width(style.Fill), style.Padding(t.Space(1), 0, 0, 0))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprintf(o.Order, number)).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Padding(t.Space(1), t.Space(3)), style.Radius(999), style.Background(style.Palette.Surface))
		if o.Note != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Note).Style(style.FontSize(t.Rem(0.85)), style.TextAlign(style.Center), style.Width(style.Fill), style.Wrap(true))
		}
	})
	return root
}
