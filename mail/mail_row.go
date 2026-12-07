package mail

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MailRow shows a message and swipes to archive; cue Swipe.
func MailRow(m Mail, archived *bool) ui.Element {
	c := ui.Current()
	if archived == nil {
		panic("mail: MailRow needs archive state")
	}
	validMail("MailRow", m)
	t := c.Theme()
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	w := root.LayoutBounds().W
	kit.Settle(root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	drag := ui.Local(root, "drag", func() ui.Point { return ui.Point{} })
	reach := float32(0)
	if w > 0 {
		reach = min(1, max(0, drag.X/(w/2)))
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.25 + 0.75*reach)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(0, t.Space(4)), s.Background(s.Palette.
			Success.Alpha(0.25+0.75*reach)), s.TextColor(s.Palette.
			AccentText)).Children(func() {
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			glyph("archive", 18).Scale(0.8+0.3*reach, 0.8+0.3*reach)
		})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Shadow(kit.Shade(0.05 + 0.06*reach)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		front := ui.Column().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2 + 6*reach, Spread: 0, Color: kit.Shade(0.05 + 0.06*reach)}), s.Cursor(s.CursorGrab)).Focusable().Label(m.Subject).Draggable(drag, ui.DraggableOptions{
			Axis: ui.Horizontal, Animation: ui.Snappy,
			Snap: func(p ui.Point) ui.Point {
				if w > 0 && p.X > w/2 {
					return ui.Point{X: w}
				}
				return ui.Point{}
			},
		})
		front.Children(func() { mailFace(m) })
		if w > 0 && kit.Resting(front) && drag.X >= w && !*archived {
			*archived = true
			*drag = ui.Point{}
			root.SetChanged()
			sound.Play(sound.Swipe)
			kit.Log("MailRow", "archived")
		}
	})
	return root
}
