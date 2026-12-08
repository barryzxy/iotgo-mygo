package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilmstripOptions tune a Filmstrip.
type FilmstripOptions struct {
	// Height of a frame; zero gives the default.
	Height float32
}

// Filmstrip shows frames on film under a playhead at pos.
func Filmstrip(label string, frames []*ui.Bitmap, pos *time.Duration, total time.Duration, o FilmstripOptions) ui.Element {
	c := ui.Current()
	pictures("Filmstrip", label, frames)
	if pos == nil || total <= 0 || *pos < 0 || *pos > total {
		panic(fmt.Sprintf("media: Filmstrip %q needs a total above 0 and pos within it", label))
	}
	t := ui.Untrack(c.Theme)
	size("Filmstrip", label, &o.Height, t.Space(16))
	hole := t.Space(1.5)
	band := hole + t.Space(1.5)
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	strip := ui.Row().Style(s.Width(s.Fill), s.Height(o.Height+2*band), s.Gap(t.Space(1)), s.Padding(band, t.Space(1)), s.Radius(t.Radius), s.Background(kit.Shade(0.86))).Role(ui.RoleImage).Label(label)
	strip.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		for x := r.X + hole; x+hole <= r.X+r.W; x += hole * 2.5 {
			p.Fill(ui.Rect{X: x, Y: r.Y + (band-hole)/2, W: hole, H: hole}, ink.Alpha(0.6), hole*0.3)
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - band + (band-hole)/2, W: hole, H: hole}, ink.Alpha(0.6), hole*0.3)
		}
	}))
	// 机位是 pos 的函数：播放器一推，头部自己滑过去，不必重挂视图。
	at := host(pos)
	f := ui.AnimateTo(func() float32 { return float32(at.Get().Seconds() / total.Seconds()) }, ui.Snappy)
	return strip.Children(func() {
		for i, img := range frames {
			fr := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(o.Height), s.Radius(t.Space(0.5)), s.Overflow(s.Clip)).Children(func() {
				ui.Image(img).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}).Key(i)
			kit.Arrive(fr, s.Transform{X: t.Space(2)}, time.Duration(i)*30*time.Millisecond)
		}
		w := t.Space(0.5)
		dx := -w / 2
		if ui.Untrack(c.Direction) == ui.RightToLeft {
			dx = w / 2
		}
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(w), s.InsetStart(func() s.Length { return s.Percent(100 * f.Get()) }), s.Background(s.Palette.Accent)).Style(s.Translate(dx, 0))
	})
}
