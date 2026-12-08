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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
	return root.Children(func() {
		// The flags ride a bools bridge, so a toggle wakes the line's fades and
		// the badge's own ink without rebuilding the plot.
		off := bools(hidden)
		chart := lines(label, labels, series, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format,
			comp: "ToggleLegend", off: off})
		chart.OnChange(func() {
			root.SetChanged()
		})
		ui.Row().Style(style.Wrap(true), style.Gap(t.Space(2))).Children(func() {
			for s, sr := range series {
				idx := s
				b := kit.Press(ui.ButtonBase().Label(sr.Name).Checked(func() bool { return !off.Get()[idx] }).Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(2.5)), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border))).Key(s)
				// The fade rides the animated handle itself: LiveOpacity follows
				// it at paint without restyling, so no snapshot is taken.
				dim := ui.AnimateTo(func() float32 { return 1 - 0.55*unit(off.Get()[idx]) }, ui.Snappy)
				b.Style(ui.LiveOpacity(dim)).Children(func() {
					ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.Radius(999), style.BorderWidth(2), style.BorderColor(tone(t, idx)), style.Background(func() style.Color { return tone(t, idx).Alpha(1 - unit(off.Get()[idx])) }))
					ui.Text(sr.Name).Style(style.FontSize(t.Rem(0.8)))
				})
				kit.Click(b, sound.Toggle, func() {
					(*hidden)[idx] = !(*hidden)[idx]
					// A copy again, so the signal sees a change: it carries its
					// own array, not the host's.
					off.Set(append([]bool(nil), *hidden...))
					root.SetChanged()
					kit.Log("ToggleLegend", "toggled", "series", idx, "hidden", (*hidden)[idx])
				})
			}
		})
	})
}
