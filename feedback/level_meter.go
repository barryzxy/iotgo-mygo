package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fall = ui.Animation{Duration: 700 * time.Millisecond, Ease: ui.EaseIn}

// LevelMeter is audio-style level bars whose peak falls back.
func LevelMeter(label string, level func() float64) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: LevelMeter needs a label")
	}
	fraction("LevelMeter", level())
	t := c.Theme()
	const n = 12
	root := ui.Row().Style(s.Gap(t.Space(0.5)), s.Height(t.Space(5)), s.Align(s.End), s.AlignSelf(s.Start)).
		Role(ui.RoleMeter).Label(label).Range(0, 1, level())
	shown := ui.AnimateTo(func() float32 { return fraction("LevelMeter", level()) }, ui.Animation{Duration: 60 * time.Millisecond})
	peak := ui.AnimateTo(func() float32 { return fraction("LevelMeter", level()) }, fall)
	ui.Effect(func() {
		v := fraction("LevelMeter", level())
		if v >= peak.Get() {
			peak.Jump(v)
		}
	})
	return root.Children(func() {
		for i := range n {
			at := float32(i+1) / n
			tint := s.Palette.Success
			switch {
			case at > 0.9:
				tint = s.Palette.Danger
			case at > 0.7:
				tint = s.Palette.Warning
			}
			bar := ui.Box().Key(i).Style(s.Width(t.Space(1.5)), s.Radius(t.Space(0.25)),
				s.Height(t.Space(1)+t.Space(4)*at))
			bar.Style(s.Background(func() s.Color {
				v, p := shown.Get(), peak.Get()
				lit := v >= at || p >= at && p < at+1.0/n
				if lit {
					return tint
				}
				return tint.Alpha(0.15)
			}))
		}
	})
}