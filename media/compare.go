package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompareOptions tune a Compare.
type CompareOptions struct {
	Before, After string
}

// Compare splits before and after at a dragged divider.
func Compare(label string, before, after *ui.Bitmap, split *float64, o CompareOptions) ui.Element {
	c := ui.Current()
	pictures("Compare", label, []*ui.Bitmap{before, after})
	if split == nil || !(*split >= 0 && *split <= 1) {
		panic(fmt.Sprintf("media: Compare %q needs a split from 0 to 1", label))
	}
	def(&o.Before, "Before")
	def(&o.After, "After")
	t := ui.Untrack(c.Theme)
	w, h := before.Size()
	at := host(split)
	s := ui.SliderBase(at, 0, 1, ui.SliderOptions{Step: 0.01}).Label(label).Style(style.Width(style.Fill), style.AspectRatio(float32(w)/float32(h)), style.Radius(t.Radius), style.Overflow(style.Clip))
	hot := kit.Hover(s)
	held := kit.Pressed(s)
	// 分割位置是一个动画值，绘制与把手放大都读它。
	f := ui.AnimateTo(func() float32 { return float32(at.Get()) }, ui.Snappy)
	grip := ui.AnimateTo(func() float32 { return unit(held.Get() || hot.Get()) }, ui.Snappy)
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	repaintOn(s, f, grip)
	s.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		settling(p, f, grip)
		x := r.X + r.W*f.Get()
		cut := ui.Rect{X: x, Y: r.Y, W: r.X + r.W - x, H: r.H}
		if rtl {
			x = r.X + r.W*(1-f.Get())
			cut = ui.Rect{X: r.X, Y: r.Y, W: x - r.X, H: r.H}
		}
		p.Image(before, r, ui.Cover)
		p.Clip(cut, 0, func() { p.Image(after, r, ui.Cover) })
		line := t.Space(0.5)
		p.Fill(ui.Rect{X: x - line/2, Y: r.Y, W: line, H: r.H}, style.Palette.Background, 0)
		d := t.Space(8) * (1 + 0.15*grip.Get())
		p.Fill(ui.Rect{X: x - d/2, Y: r.Y + r.H/2 - d/2, W: d, H: d}, style.Palette.Border, d/2)
		p.Fill(ui.Rect{X: x - d/2 + 1, Y: r.Y + r.H/2 - d/2 + 1, W: d - 2, H: d - 2}, style.Palette.Background, d/2-1)
	}))
	s.Children(func() {
		for k, name := range []string{o.Before, o.After} {
			k := k
			tag := ui.Text(name).Style(style.SingleLine(true), style.Position(style.Absolute), style.Top(t.Space(2)), style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(999), style.Background(style.Palette.Background.Alpha(0.85)), style.TextColor(style.Palette.Text)).Key(k)
			// 两端的标签各按自己那半还看不看得见淡入淡出。
			seen := ui.AnimateTo(func() float32 {
				if k == 0 {
					return unit(at.Get() > 0.15)
				}
				return unit(at.Get() < 0.85)
			}, ui.Snappy)
			tag.Style(style.Opacity(seen.Get))
			if k == 0 {
				tag.Style(style.InsetStart(t.Space(2)))
			} else {
				tag.Style(style.InsetEnd(t.Space(2)))
			}
		}
	})
	released(s, "Compare", func() float64 { return at.Peek() })
	return s
}
