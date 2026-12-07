package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageGenerating is a sheen placeholder with a percent.
func ImageGenerating(prompt string, progress float64) ui.Element {
	c := ui.Current()
	if prompt == "" || !(progress >= 0 && progress <= 1) {
		panic(fmt.Sprintf("agent: ImageGenerating %q needs a prompt and progress from 0 to 1", prompt))
	}
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius*2), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleProgress).Label(prompt).Range(0, 1, progress)
	return root.Children(func() {
		canvas := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(1.5), s.Align(s.Center), s.Justify(s.Center))
		if progress < 1 && !c.Preferences().ReduceMotion {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			ph := float64(canvas.Loop("sheen", 1600*time.Millisecond, ui.Linear))
			canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				band := r.W / 3
				x := r.X - band + float32(ph)*(r.W+2*band)
				for i, a := range []float32{0.03, 0.06, 0.03} {
					p.Fill(ui.Rect{X: x + float32(i)*band/3, Y: r.Y, W: band / 3, H: r.H}, s.Palette.Text.Alpha(a), 0)
				}
			}))
		}
		canvas.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Must("image")).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf("%.0f%%", progress*100)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Background(s.Palette.Background)).Style(s.Padding(t.Space(2), t.Space(3), t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(prompt).Style(s.FontSize(t.Rem(0.8)), s.Wrap(true))
			bar("progress", progress, s.Palette.Accent)
		})
	})
}
