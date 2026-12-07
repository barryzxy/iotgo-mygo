package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SuccessState is a drawing check, title and action.
func SuccessState(title, text, action string) (root, act ui.Element) {
	c := ui.Current()
	if title == "" {
		panic("feedback: SuccessState needs a title")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .MaxWidth(t.Space(100)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.AlignSelf(s.Center), s.MaxWidth(t.Space(100)), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6))).Role(ui.RoleStatus).Label(title)
	if once(root) {
		sound.Play(sound.Success)
		kit.Log("SuccessState", "shown")
	}
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		d := t.Space(12)
		// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		mark := ui.Box().Style(s.Width(d), s.Height(d)).Style(s.Radius(999), s.Background(s.Palette.Success.Alpha(0.12)), s.Margin(0, 0, t.Space(1), 0))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		drawn := mark.Keyframes("draw", grow, ui.KeyframeOptions{Delay: 120 * time.Millisecond})
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.MoveTo(r.X+r.W*0.3, r.Y+r.H*0.52).LineTo(r.X+r.W*0.45, r.Y+r.H*0.66).LineTo(r.X+r.W*0.71, r.Y+r.H*0.36)
			p.StrokePath(path.Trim(0, drawn), t.Space(0.75), s.Palette.Success)
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)), s.TextAlign(s.Center))
		if text != "" {
			kit.Muted(text).Style(s.TextAlign(s.Center))
		}
		if action != "" {
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			act = button(action, true).Style(s.Margin(t.Space(2), 0, 0, 0))
			kit.Click(act, sound.Tap, func() {
				kit.Log("SuccessState", "action")
			})
		}
	})
	return root, act
}
