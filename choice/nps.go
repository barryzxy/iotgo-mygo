package choice

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NPSOptions tune an NPS.
type NPSOptions struct {
	Low, High string
}

// NPS is a 0 to 10 scale; -1 is unanswered.
func NPS(label string, score *int, o NPSOptions) ui.Element {
	c := ui.Current()
	if label == "" || score == nil || *score < -1 || *score > 10 {
		panic("choice: NPS needs a label and a score from -1 to 10")
	}
	if o.Low == "" {
		o.Low = "Not likely"
	}
	if o.High == "" {
		o.High = "Very likely"
	}
	t := ui.Untrack(c.Theme)
	sel := ptrInt(score)
	root := ui.Column().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start))
	return root.Children(func() {
		group := ui.RadioGroup(func() {
			for i := range 11 {
				i := i
				band := s.Palette.Success
				switch {
				case i <= 6:
					band = s.Palette.Danger
				case i <= 8:
					band = s.Palette.Warning
				}
				n := strconv.Itoa(i)
				cell := ui.RadioBase(sel, i).Label(n).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Key(i)
				cell.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					if sel.Get() == i {
						return band
					}
					return band.Alpha(0.08)
				}, quick).Get), s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
					if sel.Get() == i {
						return band
					}
					return band.Alpha(0.35)
				}, quick).Get), s.TextColor(ui.AnimateColorTo(func() s.Color {
					if sel.Get() == i {
						return s.Palette.AccentText
					}
					return s.Palette.Text
				}, quick).Get), s.Hover(s.Background(band.Alpha(0.18))), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
				kit.Press(cell).Children(func() { ui.Text(n) })
				kit.Change(cell, sound.Select, func() {
					root.SetChanged()
					kit.Log("NPS", "scored", "score", sel.Get())
				})
			}
		})
		group.Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)))
		ui.Row().Children(func() {
			kit.Muted(o.Low).Style(s.FontSize(t.Rem(0.8)))
			ui.Spacer()
			kit.Muted(o.High).Style(s.FontSize(t.Rem(0.8)))
		})
	})
}
