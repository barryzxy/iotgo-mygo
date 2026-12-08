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
	// The drag is read from the pointer. visualY is how far the pointer has carried
	// the selection since it pressed, and the end of it is mirrored in a signal
	// so
	// the ghost's height and its hours follow the drag: the host's *time.Time is not
	// something a binding can read.
	visualY := ui.NewSignal(float32(0))
	anchor := ui.NewSignal(float32(0))
	pressed := ui.NewSignal(false)
	held := ui.NewSignal(false)
	moved := ui.NewSignal(false)
	until := ptrTime(end)
	createdBy := ptrBool(created)
	root.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			pressed.Set(true)
			anchor.Set(ev.Window.Y)
		case ui.PointerMove:
			if !pressed.Get() {
				return
			}
			dy := ev.Window.Y - anchor.Get()
			anchor.Set(ev.Window.Y)
			if dy == 0 {
				return
			}
			held.Set(true)
			visualY.Set(visualY.Get() + dy)
			moved.Set(true)
			until.Set(start.Add(time.Duration(visualY.Get()/hourH) * time.Hour))
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
			if !held.Get() {
				return
			}
			held.Set(false)
			if moved.Get() {
				moved.Set(false)
				visualY.Set(0)
				if until.Get().After(*start) {
					createdBy.Set(true)
					sound.Play(sound.Pop)
					kit.Log("DragCreate", "created", "minutes", int(until.Get().Sub(*start).Minutes()))
				}
			}
		}
	})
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
		area.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.SurfaceHover.Alpha(0.4).Mix(s.Palette.Accent.Alpha(0.08), unit(held.Get()))
		}, ui.Snappy).Get))
		area.Draw(func(p *ui.Painter, r ui.Rect) { p.Line(r.X, r.Y+hourH, r.X+r.W, r.Y+hourH, 1, s.Palette.Border) })
		// The ghost's height is one animated value read by both the face and the
		// choice between the hint and the ghost, made once here rather than keyed on
		// the element as the old AnimateTo call did.
		grow := ui.AnimateTo(func() float32 { return max(0, min(float32(until.Get().Sub(*start).Hours()), 2)) * hourH }, ui.Snappy)
		area.Children(func() {
			ui.Show(func() bool { return grow.Get() < 1 },
				func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1.5)), s.TextColor(s.Palette.TextMuted)).Children(func() {
						glyph("mouse-pointer-2", 14)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Label).Style(s.FontSize(t.Rem(0.75)))
					})
				},
				func() {
					// TODO(mygo 1.0): .Left(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Right(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ghost := ui.Column().Style(s.Position(s.Absolute), s.Left(t.Space(1)), s.Right(t.Space(1)), s.Top(0), s.Height(func() float32 { return grow.Get() }), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Space(1)), s.BorderWidth(1), s.BorderColor(s.Palette.
						Accent), s.Background(s.Palette.
						Accent.Alpha(0.16)), s.TextColor(s.Palette.
						Accent))
					ghost.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(func() string { return start.Format("15:04") + "–" + until.Get().Format("15:04") }).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
					})
				})
		})
	})
	return root
}
