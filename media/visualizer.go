package media

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VisualizerOptions tune a Visualizer.
type VisualizerOptions struct {
	// Bars counts the bands; zero gives 48.
	Bars int
	// Size is the ring's width; zero gives the default.
	Size float32
}

// Visualizer rings moving bars around a cover while playing.
func Visualizer(label string, art *ui.Bitmap, playing *bool, o VisualizerOptions) ui.Element {
	c := ui.Current()
	if playing == nil {
		panic(fmt.Sprintf("media: Visualizer %q needs state", label))
	}
	if label == "" || o.Bars < 0 {
		panic(fmt.Sprintf("media: Visualizer %q needs a label and bars not negative", label))
	}
	if o.Bars == 0 {
		o.Bars = 48
	}
	t := ui.Untrack(c.Theme)
	size("Visualizer", label, &o.Size, t.Space(56))
	box := ui.Box().Style(s.Width(o.Size), s.Height(o.Size)).Style(s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleImage).Label(label)
	hs := bands(box, o.Bars, playing)
	r0, reach := o.Size*0.3, o.Size*0.17
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		bw := float32(2*math.Pi) * r0 / float32(len(hs)) * 0.55
		for i, h := range hs {
			a := 2*math.Pi*float64(i)/float64(len(hs)) - math.Pi/2
			dx, dy := float32(math.Cos(a)), float32(math.Sin(a))
			l := max(t.Space(0.5), h.Get()*reach)
			var bar ui.Path
			bar.MoveTo(cx+dx*r0, cy+dy*r0).LineTo(cx+dx*(r0+l), cy+dy*(r0+l))
			p.StrokePath(&bar, bw, t.Accent.Mix(t.Success, float32(i)/float32(len(hs))))
		}
	}))
	// 唱片的微胀跟着 playing 走，宿主一改，封面自己回弹。
	on := host(playing)
	return box.Children(func() {
		cover(art, r0*1.76).Style(s.Radius(999), s.Scale(func() float32 { return 1 + 0.04*unit(on.Get()) }), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
	})
}
