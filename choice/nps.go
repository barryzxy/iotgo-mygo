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
	// Low and High caption the ends; "Not likely", "Very likely".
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(1.5)), s.AlignSelf(s.Start))
	return root.Children(func() {
		changed := false
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.RadioGroup(func() {
			for i := range 11 {
				band := s.Palette.Success
				switch {
				case i <= 6:
					band = s.Palette.Danger
				case i <= 8:
					band = s.Palette.Warning
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				n := strconv.Itoa(i)
				cell := ui.RadioBase(score, i).Label(n).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))
				bg, edge, fg := band.Alpha(0.08), band.Alpha(0.35), s.Palette.Text
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if *score == i {
					bg, edge, fg = band, band, s.Palette.AccentText
				} else if cell.Hovered() {
					bg = band.Alpha(0.18)
				}
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				cell.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return edge }, quick).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, quick).Get))
				kit.Press(cell).Children(func() { ui.Text(n) })
				changed = kit.Changed(cell, sound.Select) || changed
			}
		}).Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)))
		if changed {
			root.SetChanged()
			kit.Log("NPS", "scored", "score", *score)
		}
		ui.Row().Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Low).Style(s.FontSize(t.Rem(0.8)))
			ui.Spacer()
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.High).Style(s.FontSize(t.Rem(0.8)))
		})
	})
}
