package schedule

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FocusBlock is one focus interval as day fractions.
type FocusBlock struct {
	Start, End float64
}

// FocusTimeOptions word the card; Total takes "3h 30m".
type FocusTimeOptions struct{ Title, Total string }

// FocusTime shows focus blocks in a day bar.
func FocusTime(blocks []FocusBlock, o FocusTimeOptions) ui.Element {
	c := ui.Current()
	if len(blocks) == 0 {
		panic("schedule: FocusTime needs blocks")
	}
	def(&o.Title, "Focus time")
	def(&o.Total, "%s of focus")
	sum := 0.0
	for i, block := range blocks {
		if block.Start < 0 || block.End <= block.Start || block.End > 1 || !finite(block.Start) || !finite(block.End) {
			panic(fmt.Sprintf("schedule: FocusTime block %d is invalid", i))
		}
		sum += block.End - block.Start
	}
	if sum > 1 {
		panic("schedule: FocusTime blocks overlap past a day")
	}
	t := c.Theme()
	minutes := int(math.Round(sum * 24 * 60))
	root := card()
	root.Children(func() {
		kit.CardHead("target", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Total, fmt.Sprintf("%dh %02dm", minutes/60, minutes%60)), s.Palette.Accent)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(8)), s.Radius(t.Radius), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := bar.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			bar.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
				for h := 1; h < 24; h++ {
					x := r.X + r.W*float32(h)/24
					p.Line(x, r.Y+r.H*0.7, x, r.Y+r.H, 1, s.Palette.Border)
				}
				for _, block := range blocks {
					x := r.X + r.W*float32(block.Start)
					w := r.W * float32(block.End-block.Start) * grow
					p.Fill(ui.Rect{X: x, Y: r.Y + t.Space(1), W: w, H: r.H - t.Space(2)}, s.Palette.Accent.Alpha(0.85), t.Space(1))
				}
			}))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				for _, h := range []int{0, 6, 12, 18, 24} {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf("%02d", h)).Style(s.FontSize(t.Rem(0.6)), s.NoShrink(true))
				}
			})
		})
	})
	return root
}
