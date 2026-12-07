package schedule

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DragCreateOptions are the drag-create labels.
type DragCreateOptions struct{ Label string }

// DragCreate drags over hours to create an event; cue Pop.
func DragCreate(start, end *time.Time, created *bool, o DragCreateOptions) ui.Element {
	c := ui.Current()
	if start == nil || start.IsZero() || end == nil || created == nil {
		panic("schedule: DragCreate needs start and state")
	}
	def(&o.Label, "Drag to create")
	t := c.Theme()
	hourH := t.Space(12)
	// TODO(mygo 1.0): .Height(2 * hourH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Height(2*hourH), s.Gap(t.Space(2)), s.Cursor(s.CursorGrab)).Role(ui.RoleGroup).Label(o.Label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	visualY := ui.Local(root, "visualY", func() float32 { return 0 })
	moved := ui.Local(root, "moved", func() bool { return false })
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	_, dy, held := root.Dragged()
	if held {
		*visualY += dy
		if dy != 0 {
			*moved = true
			*end = start.Add(time.Duration(float32(*visualY)/hourH) * time.Hour)
		}
	}
	span := float32(end.Sub(*start).Hours())
	root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(t.Space(11)), s.NoShrink(true)).Children(func() {
			for h := range 2 {
				// TODO(mygo 1.0): .Height(hourH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Height(hourH)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(start.Add(time.Duration(h) * time.Hour).Format("15:04")).Style(s.FontSize(t.Rem(0.65)))
				})
			}
		})
		area := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		area.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(0.4).Mix(s.Palette.Accent.Alpha(0.08), unit(held)) }, ui.Snappy).Get))
		area.Draw(func(p *ui.Painter, r ui.Rect) { p.Line(r.X, r.Y+hourH, r.X+r.W, r.Y+hourH, 1, s.Palette.Border) })
		area.Children(func() {
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			grow := area.AnimateTo("ghost", max(0, min(span, 2))*hourH, ui.Snappy)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if grow < 1 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1.5)), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("mouse-pointer-2", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Label).Style(s.FontSize(t.Rem(0.75)))
				})
				return
			}
			// TODO(mygo 1.0): .Left(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Right(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(grow) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ghost := ui.Column().Style(s.Position(s.Absolute), s.Left(t.Space(1)), s.Right(t.Space(1)), s.Top(0), s.Height(grow), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Space(1)), s.BorderWidth(1), s.BorderColor(s.Palette.
				Accent), s.Background(s.Palette.
				Accent.Alpha(0.16)), s.TextColor(s.Palette.
				Accent))
			ghost.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(start.Format("15:04")+"–"+end.Format("15:04")).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
			})
		})
	})
	if !held && *moved {
		*moved = false
		*visualY = 0
		if end.After(*start) {
			*created = true
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("DragCreate", "created", "minutes", int(end.Sub(*start).Minutes()))
		}
	}
	return root
}
