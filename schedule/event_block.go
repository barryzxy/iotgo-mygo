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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	dragY := ui.NewSignal(0)
	visualY := ui.NewSignal(0)
	moved := ui.NewSignal[bool](false)
	held := ui.NewSignal[bool](false)
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	root.AnimatePose(s.Transform{Y: *visualY, Scale: 1 + 0.02*unit(held.Peek())}, ui.Snappy)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		return ink.Alpha(0.14).Mix(ink.Alpha(0.24), unit(held.Peek() || root.Hovered()))
	}, ui.Snappy).Get))
	if held.Peek() {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		root.Style(s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: kit.Shade(0.14)}))
	}
	root.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: t.Space(1), H: r.H}, ink, 0) })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(ink.Mix(t.Text, 0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)), s.TextColor(ink.Mix(t.Text, 0.35))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(event.Title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(eventText(*event, event.Start.Location())).Style(s.FontSize(t.Rem(0.7)))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if event.Place != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(event.Place).Style(s.FontSize(t.Rem(0.7)), s.SingleLine(true), s.MinWidth(0), s.Opacity(0.8))
			}
		})
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		glyph("grip-vertical", 14).Style(s.TextColor(ink), s.AlignSelf(s.Center))
	})
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	_, dy, drag := root.Dragged()
	held.Set(drag)
	if drag {
		*dragY += dy
		*visualY += dy
		steps := int(*dragY / t.Space(12))
		if steps != 0 {
			delta := time.Duration(steps) * time.Hour
			event.Start, event.End = event.Start.Add(delta), event.End.Add(delta)
			*dragY -= float32(steps) * t.Space(12)
			moved.Set(true)
			root.SetChanged()
		}
	} else {
		*dragY = 0
		*visualY = 0
		if moved.Peek() {
			moved.Set(false)
			sound.Play(sound.Drop)
			kit.Log("EventBlock", "moved", "start", event.Start.Format("15:04"))
		}
	}
	return root
}
