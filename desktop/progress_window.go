package desktop

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProgressWindowOptions word the window; Count formats done of total.
type ProgressWindowOptions struct{ Detail, Count, Cancel, Done, Icon string }

// ProgressWindow shows a task's progress with a cancel; cue Tap.
func ProgressWindow(title string, done, total int, o ProgressWindowOptions) (root, cancel ui.Element) {
	c := ui.Current()
	def(&o.Count, "%d of %d items")
	def(&o.Cancel, "Cancel")
	def(&o.Done, "Done")
	def(&o.Icon, "download")
	if strings.TrimSpace(title) == "" || total <= 0 || done < 0 || done > total {
		panic(fmt.Sprintf("desktop: ProgressWindow %q needs 0 <= done <= total and total > 0, got %d of %d", title, done, total))
	}
	t := c.Theme()
	finished := done == total
	root = window().Role(ui.RoleGroup)
	root.Children(func() {
		titleBar(title, true, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start), s.Padding(t.Space(4))).Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(finished)
			mark := o.Icon
			if finished {
				mark = "check"
			}
			ink := t.Accent.Mix(t.Success, unit(finished))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tile(mark, ink, t.Space(10)), s.Transform{Scale: 0.7}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if o.Detail != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Detail).Style(s.FontSize(t.Rem(0.74)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
				c.Key("bar")
				// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				fill := bar.AnimateTo("fill", float32(done)/float32(total), ui.Smooth)
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				paint := bar.AnimateColor("ink", t.Accent.Mix(t.Success, unit(finished)), ui.Snappy)
				bar.Draw(func(p *ui.Painter, r ui.Rect) {
					if fill > 0 {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, paint, r.H/2)
					}
				})
				c.Key("actions")
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf(o.Count, done, total)).Style(s.FontSize(t.Rem(0.74)), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					label := o.Cancel
					if finished {
						label = o.Done
					}
					c.Key("cancel")
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cancel = kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
					cancel.Background(cancel.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(cancel.Hovered())), ui.Snappy))
					cancel.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(label).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					})
					if cancel.Clicked() {
						sound.Play(sound.Tap)
						kit.Log("ProgressWindow", "closed", "finished", finished)
					}
				})
			})
		})
	})
	return root, cancel
}
