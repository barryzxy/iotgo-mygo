package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpectrumOptions tune a Spectrum.
type SpectrumOptions struct {
	// Bars counts the bands; zero gives 24.
	Bars int
	// Height of the bars; zero gives the default.
	Height float32
}

// Spectrum moves its bars like a spectrum while playing.
func Spectrum(label string, playing bool, o SpectrumOptions) ui.Element {
	c := ui.Current()
	if label == "" || o.Bars < 0 {
		panic(fmt.Sprintf("media: Spectrum %q needs a label and bars not negative", label))
	}
	if o.Bars == 0 {
		o.Bars = 24
	}
	t := c.Theme()
	size("Spectrum", label, &o.Height, t.Space(20))
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(s.Width(s.Fill), s.Height(o.Height)).Role(ui.RoleImage).Label(label)
	hs := bands(box, o.Bars, playing)
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := r.W / float32(len(hs))
		for i, h := range hs {
			bh := max(t.Space(0.5), h*r.H)
			p.Fill(ui.Rect{X: r.X + float32(i)*w + w*0.15, Y: r.Y + r.H - bh, W: w * 0.7, H: bh}, t.Accent.Mix(t.Success, float32(i)/float32(len(hs))), w*0.2)
		}
	}))
}
