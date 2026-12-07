package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ToggleLegendOptions tune a ToggleLegend.
type ToggleLegendOptions = LineOptions

// ToggleLegend draws lines whose legend hides series by hidden.
func ToggleLegend(label string, labels []string, series []Series, hidden *[]bool, at *int, o ToggleLegendOptions) ui.Element {
	c := ui.Current()
	if hidden == nil || len(*hidden) != len(series) {
		panic(fmt.Sprintf("chart: ToggleLegend %q needs a hidden flag per series", label))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	return root.Children(func() {
		off := *hidden
		chart := lines(label, labels, series, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format,
			comp: "ToggleLegend", off: off})
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if chart.Changed() {
			root.SetChanged()
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Wrap(true), style.Gap(t.Space(2))).Children(func() {
			for s, sr := range series {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(s)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(sr.Name).Checked(!off[s]).Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2.5)), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border)))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				dim := 1 - 0.55*b.AnimateTo("off", unit(off[s]), ui.Snappy)
				b.Style(ui.LiveOpacity(dim)).Children(func() {
					// TODO(mygo 1.0): .Border(tone(t, s)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(tone(t, s).Alpha(1 - unit(off[s]))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(style.Radius(999), style.BorderWidth(2), style.BorderColor(tone(t, s)), style.Background(tone(t, s).Alpha(1-unit(off[s]))))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(sr.Name).Style(style.FontSize(t.Rem(0.8)))
				})
				if kit.Clicked(b, sound.Toggle) {
					(*hidden)[s] = !off[s]
					root.SetChanged()
					kit.Log("ToggleLegend", "toggled", "series", s, "hidden", (*hidden)[s])
				}
			}
		})
	})
}
