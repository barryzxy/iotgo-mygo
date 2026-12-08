package media

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DrumPadOptions tune a DrumPad.
type DrumPadOptions struct {
	// Names label the pads; the piece names when empty.
	Names []string
	// Columns per row; zero gives 3.
	Columns int
}

// DrumPad pads play drums and flash; hit is the last.
func DrumPad(label string, pads []sound.Piece, hit *int, o DrumPadOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(pads) == 0 || len(o.Names) != 0 && len(o.Names) != len(pads) || o.Columns < 0 {
		panic(fmt.Sprintf("media: DrumPad %q needs a label, pads, a name each or none and columns not negative", label))
	}
	for _, p := range pads {
		if int(p) >= len(sound.Pieces()) {
			panic(fmt.Sprintf("media: DrumPad %q has unknown %v", label, p))
		}
	}
	chosen("DrumPad", label, hit, -1, len(pads))
	if len(o.Names) == 0 {
		for _, p := range pads {
			s := p.String()
			o.Names = append(o.Names, strings.ToUpper(s[:1])+s[1:])
		}
	}
	if o.Columns == 0 {
		o.Columns = 3
	}
	t := ui.Untrack(c.Theme)
	tones := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	sel := host(hit)
	padEls := make([]ui.Element, len(pads))
	root.Children(func() {
		for r := 0; r < len(pads); r += o.Columns {
			r := r
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Key(r).Children(func() {
				for i := r; i < r+o.Columns; i++ {
					i := i
					if i >= len(pads) {
						ui.Box().Style(s.Grow(1), s.Basis(0)).Key(i)
						continue
					}
					padEls[i] = kit.Press(ui.ButtonBase().Label(o.Names[i]).Style(s.Grow(1), s.Basis(0), s.AspectRatio(1.4), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*1.5))).Key(i)
				}
			})
		}
	})
	for i, b := range padEls {
		i, b := i, b
		// 一击一闪：每次击键让关键帧重放一段亮起到回落，颜色绑定读它。
		run := ui.NewSignal(0)
		tint := tones[i%len(tones)]
		lit := flash(run)
		onStrike(b, func() {
			run.Set(run.Peek() + 1)
			sel.Set(i)
			root.SetChanged()
			sound.PlayDrum(pads[i])
			kit.Log("DrumPad", "hit", "pad", i)
		})
		b.Style(s.Background(func() s.Color { return tint.Alpha(0.14 + 0.6*lit.Get()) }), s.BorderWidth(1),
			s.BorderColor(func() s.Color { return tint.Alpha(0.4 + 0.4*lit.Get()) })).
			Children(func() { ui.Text(o.Names[i]).Style(s.SingleLine(true), s.FontWeight(s.Bold)) })
	}
	return root
}
