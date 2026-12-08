package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Signal is four rising bars, strength 0 to 4.
func Signal(label string, strength func() int) ui.Element {
	c := ui.Current()
	s0 := strength()
	if label == "" || s0 < 0 || s0 > 4 {
		panic("feedback: Signal needs a label and a strength from 0 to 4")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Gap(t.Space(0.5)), s.Height(t.Space(4)), s.Align(s.End), s.AlignSelf(s.Start)).
		Role(ui.RoleMeter).Label(label).Range(0, 4, float64(s0))
	return root.Children(func() {
		for i := range 4 {
			a := ui.Snappy
			a.Delay = time.Duration(i) * 50 * time.Millisecond
			bar := ui.Box().Key(i).Style(s.Width(t.Space(1)), s.Radius(t.Space(0.25)), s.Background(s.Palette.Text.Alpha(0.15)), s.Height(t.Space(1)*float32(i+1)))
			bar.Children(func() {
				litAmt := ui.AnimateTo(func() float32 { return unit(i < strength()) }, a)
				rise := ui.Keyframes(grow, ui.KeyframeOptions{Delay: a.Delay})
				ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.InsetEnd(0), s.Bottom(0), s.Radius(t.Space(0.25)), s.Background(s.Palette.Text),
					s.Height(func() s.Length { return s.Percent(litAmt.Get() * rise.Get() * 100) }))
			})
		}
	})
}
