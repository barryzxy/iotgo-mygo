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
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start), s.Padding(t.Space(4))).Children(func() {
			c.Key(finished)
			mark := o.Icon
			if finished {
				mark = "check"
			}
			ink := t.Accent.Mix(t.Success, unit(finished))
			kit.Arrive(tile(mark, ink, t.Space(10)), s.Transform{Scale: 0.7}, 0)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2))).Children(func() {
				ui.Text(title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if o.Detail != "" {
					kit.Muted(o.Detail).Style(s.FontSize(t.Rem(0.74)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
				bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(1.5)), s.Radius(999), s.Background(s.Palette.SurfaceHover)).Key("bar")
				fill := ui.AnimateTo(func() float32 { return float32(done) / float32(total) }, ui.Smooth).Get()
				paint := ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.Success, unit(finished)) }, ui.Snappy).Get()
				bar.Draw(func(p *ui.Painter, r ui.Rect) {
					if fill > 0 {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, paint, r.H/2)
					}
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					kit.Numeric(fmt.Sprintf(o.Count, done, total)).Style(s.FontSize(t.Rem(0.74)), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					label := o.Cancel
					if finished {
						label = o.Done
					}
					cancel = kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Key("cancel")
					cancel.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(cancel.Hovered())) }, ui.Snappy).Get))
					cancel.Children(func() {
						ui.Text(label).Style(s.FontSize(t.Rem(0.76)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
					})
					cancel.OnClick(func() {
						sound.Play(sound.Tap)
						kit.Log("ProgressWindow", "closed", "finished", finished)
					})
				}).Key("actions")
			})
		})
	})
	return root, cancel
}
