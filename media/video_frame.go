package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VideoFrameOptions tune a VideoFrame.
type VideoFrameOptions struct {
	Play, Seek string
}

// VideoFrame is a poster with play and controls.
func VideoFrame(label string, poster *ui.Bitmap, pos *time.Duration, total time.Duration, playing *bool, o VideoFrameOptions) ui.Element {
	c := ui.Current()
	pictures("VideoFrame", label, []*ui.Bitmap{poster})
	if pos == nil || playing == nil || total <= 0 || *pos < 0 || *pos > total {
		panic(fmt.Sprintf("media: VideoFrame %q needs a total above 0, a pos within it and state", label))
	}
	def(&o.Play, "Play")
	def(&o.Seek, "Position")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	now := c.Now()
	advance(root, now, pos, total, playing, "VideoFrame")
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	return root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(kit.Shade(0.9))).
			Children(func() {
				shot := ui.Image(poster).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill))
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				shot.AnimatePose(s.Transform{Scale: 1 + 0.03*unit(*playing)}, ui.Smooth)
				if *playing {
					return
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("overlay")
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
				wrap := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).
					Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Exit: &ui.Motion{Scale: 1.2}})
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(wrap, s.Transform{Scale: 0.8}, 0).Children(func() {
					b := round(o.Play, "play", t.Space(16))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("plate", kit.Shade(0.45+0.15*unit(b.Hovered())), ui.Snappy)).TextColor(ink)
					// TODO(mygo 1.0): this handler changes *playing, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						*playing = true
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("VideoFrame", "played")
						advance(root, now, pos, total, playing, "VideoFrame")
					})
				})
			})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Changed() {
				root.SetChanged()
				advance(root, now, pos, total, playing, "VideoFrame")
			}
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if SeekBar(o.Seek, pos, total, total, SeekBarOptions{}).Style(s.Grow(1)).Changed() {
				root.SetChanged()
			}
		})
		if *playing {
			// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
			c.AnimationFrame()
		}
	})
}
