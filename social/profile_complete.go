package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProfileStep is one profile completion step.
type ProfileStep struct {
	ID, Title string
	Done      bool
}

// ProfileCompleteOptions word the card; Complete takes done and total.
type ProfileCompleteOptions struct{ Title, Complete, Done string }

// ProfileComplete shows steps needed to finish a profile.
func ProfileComplete(steps []ProfileStep, o ProfileCompleteOptions) ui.Element {
	c := ui.Current()
	if len(steps) == 0 {
		panic("social: ProfileComplete needs steps")
	}
	ids := make([]string, len(steps))
	done := 0
	for i, step := range steps {
		if step.Title == "" {
			panic(fmt.Sprintf("social: ProfileComplete step %q needs a title", step.ID))
		}
		ids[i] = step.ID
		if step.Done {
			done++
		}
	}
	unique("ProfileComplete", ids)
	def(&o.Title, "Complete your profile")
	def(&o.Complete, "%d/%d complete")
	def(&o.Done, "All set")
	t := c.Theme()
	share := float32(done) / float32(len(steps))
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3.5))).Children(func() {
			meter := ui.Box().Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
			//// The arc eases to the share the steps add up to; the watch
			//// is what makes the Draw run again while it moves, since a Draw
			//// follows nothing on its own.
			fill := ui.AnimateTo(func() float32 { return share }, ui.Smooth)
			ui.Watch(fill.Get, func(_, _ float32) { meter.Repaint() })
			meter.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(0.75)
				p.StrokePath(ring(cx, cy, rad), t.Space(1.25), s.Palette.SurfaceHover)
				if v := fill.Get(); v > 0 {
					p.StrokePath(ring(cx, cy, rad).Trim(0, v), t.Space(1.25), s.Palette.Success)
				}
			}))
			meter.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf("%d%%", done*100/len(steps))).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Complete, done, len(steps))).Style(s.FontSize(t.Rem(0.78)), s.TextColor(s.Palette.TextMuted))
			})
			// How many steps came in cannot move after the view is made, so the chip
			// only needs its key to be found by, not a branch that re-runs.
			if done == len(steps) {
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success).Key("done"), s.Transform{Scale: 0.6}, 0)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(0, t.Space(1.5), t.Space(1.5), t.Space(1.5)))
		list.Children(func() {
			for i, step := range steps {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(step.ID)
				// Done rows are already settled, so only the undone ones lighten on hover.
				hovered := ui.NewSignal(false)
				row.OnHover(hovered.Set)
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hovered.Get() && !step.Done))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					mark, ink := "circle", s.Palette.TextMuted
					if step.Done {
						mark, ink = "circle-check-big", s.Palette.Success
					}
					glyph(mark, 18).Style(s.TextColor(ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					title := ui.Text(step.Title).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if step.Done {
						title.Style(s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
					} else {
						glyph("chevron-right", 16).Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			}
		})
	})
	return root
}
