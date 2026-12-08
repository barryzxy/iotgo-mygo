package schedule

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EventBlock drags a duration block; cue Drop.
func EventBlock(event *Event) ui.Element {
	c := ui.Current()
	if event == nil {
		panic("schedule: EventBlock needs an event")
	}
	validEvent("EventBlock", *event)
	t := c.Theme()
	ink := inks(t)[event.Tint]
	height := float32(event.End.Sub(event.Start)) / float32(time.Hour) * t.Space(12)
	// TODO(mygo 1.0): .Height(height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Height(height), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2), t.Space(1.5), t.Space(3)), s.Radius(t.Radius), s.Overflow(s.Clip), s.Cursor(s.CursorGrab)).Role(ui.RoleGroup).Label(event.Title)
	// The drag is read from the pointer and its two numbers are signals the face
	// binds: dragY is how far the block has moved within the hour it is being
	// dragged out of, visualY how far the pointer has carried it since it pressed.
	// The whole hours go back into the event's times, so the printed hours read the
	// event through a function too.
	hourH := t.Space(12)
	dragY := ui.NewSignal(float32(0))
	visualY := ui.NewSignal(float32(0))
	anchor := ui.NewSignal(float32(0))
	pressed := ui.NewSignal(false)
	moved := ui.NewSignal(false)
	held := ui.NewSignal(false)
	hovered := ui.NewSignal(false)
	// The pose is live rather than styled: a drag moves the block at paint and
	// lays
	// nothing out, which is what the old per-frame AnimatePose did.
	root.Style(ui.LivePose(ui.AnimatedPose{
		Y:     ui.AnimateTo(visualY.Get, ui.Snappy),
		Scale: ui.AnimateTo(func() float32 { return 1 + 0.02*unit(held.Get()) }, ui.Snappy),
	}))
	root.OnHover(hovered.Set)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return ink.Alpha(0.14).Mix(ink.Alpha(0.24), unit(held.Get() || hovered.Get()))
	}, ui.Snappy).Get))
	// The block lifts a shadow while the pointer holds it, as the build-time branch
	// did on the frames it was dragged.
	root.Style(s.Shadow(func() []s.BoxShadow {
		if !held.Get() {
			return nil
		}
		return []s.BoxShadow{{X: 0, Y: 6, Blur: 16, Spread: 0, Color: kit.Shade(0.14)}}
	}))
	root.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: t.Space(1), H: r.H}, ink, 0) })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(ink.Mix(t.Text, 0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)), s.TextColor(ink.Mix(t.Text, 0.35))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(event.Title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(func() string { return eventText(*event, event.Start.Location()) }).Style(s.FontSize(t.Rem(0.7)))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if event.Place != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(event.Place).Style(s.FontSize(t.Rem(0.7)), s.SingleLine(true), s.MinWidth(0), s.Opacity(0.8))
			}
		})
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		glyph("grip-vertical", 14).Style(s.TextColor(ink), s.AlignSelf(s.Center))
	})
	// The block answers the pointer itself: a press waits for a move to become a
	// drag, a move carries the event by whole hours and keeps the remainder, and a
	// release drops what is left and says so once, as the old frame pass did
	// with
	// Dragged(). The deltas are taken in window coordinates because the block moves
	// under the pointer as it drags: in its own box a drag would read no
	// movement
	// at all.
	root.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			pressed.Set(true)
			anchor.Set(ev.Window.Y)
		case ui.PointerMove:
			// A move that no press leads is the pointer passing over the block.
			if !pressed.Get() {
				return
			}
			dy := ev.Window.Y - anchor.Get()
			anchor.Set(ev.Window.Y)
			if dy == 0 {
				return
			}
			held.Set(true)
			dragY.Set(dragY.Get() + dy)
			visualY.Set(visualY.Get() + dy)
			if steps := int(dragY.Get() / hourH); steps != 0 {
				delta := time.Duration(steps) * time.Hour
				event.Start, event.End = event.Start.Add(delta), event.End.Add(delta)
				dragY.Set(dragY.Get() - float32(steps)*hourH)
				moved.Set(true)
			}
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
			if !held.Get() {
				return
			}
			held.Set(false)
			dragY.Set(0)
			visualY.Set(0)
			if moved.Get() {
				moved.Set(false)
				sound.Play(sound.Drop)
				kit.Log("EventBlock", "moved", "start", event.Start.Format("15:04"))
			}
		}
	})
	return root
}
