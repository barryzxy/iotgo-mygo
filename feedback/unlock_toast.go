package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var shine = []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}}

// UnlockToast is an achievement toast with a shine passing once.
func UnlockToast(title, text string, open *bool) ui.Element {
	c := ui.Current()
	if title == "" || open == nil {
		panic("feedback: UnlockToast needs a title and open state")
	}
	t := c.Theme()
	root := ui.Column().Style(s.Align(s.Start))
	return root.Children(func() {
		if !*open {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("toast")
		card := toastFace(ui.Row()).Style(s.Align(s.Center), s.Overflow(s.Clip)).Role(ui.RoleStatus).Label(title)
		if once(card) {
			sound.Play(sound.Success)
			kit.Log("UnlockToast", "shown")
		}
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		kit.Arrive(card, s.Transform{Scale: 0.9}, 0).Transition(ui.ElementTransition{Exit: &ui.Motion{Scale: 0.95}})
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		k := card.Keyframes("shine", shine, ui.KeyframeOptions{Delay: 200 * time.Millisecond})
		card.DrawOver(kit.Inside(t.Radius+2, func(p *ui.Painter, r ui.Rect) {
			if k <= 0 || k >= 1 {
				return
			}
			w := r.W * 0.35
			x := r.X - w + (r.W+w)*k
			band := ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{{Color: s.Palette.Warning.Alpha(0), At: 0}, {Color: s.Palette.Warning.Alpha(0.25), At: 0.5}, {Color: s.Palette.Warning.Alpha(0), At: 1}}}
			p.FillGradient(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, band, 0)
		}))
		card.Children(func() {
			// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.16)), s.TextColor(s.Palette.
				Warning)).Children(func() { ui.Icon(icon.Must("trophy")).Size(t.Space(5), t.Space(5)) })
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(title).Style(s.FontWeight(s.Bold))
				if text != "" {
					kit.Muted(text)
				}
			})
		})
	})
}
