package mail

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutoReply is one automatic reply configuration.
type AutoReply struct {
	Enabled    bool
	Start, End time.Time
	Message    string
}

// OutOfOfficeOptions word the switch, fields and status line.
type OutOfOfficeOptions struct{ Enabled, Start, End, Message, Range, Off, DateFormat string }

// OutOfOffice edits automatic reply dates and message; cue Toggle.
func OutOfOffice(value *AutoReply, o OutOfOfficeOptions) ui.Element {
	c := ui.Current()
	if value == nil || value.Start.IsZero() || value.End.IsZero() || value.End.Before(value.Start) {
		panic("mail: OutOfOffice needs a valid range")
	}
	def(&o.Enabled, "Out of office")
	def(&o.Start, "Start")
	def(&o.End, "End")
	def(&o.Message, "Message")
	def(&o.Range, "Replying %s – %s")
	def(&o.Off, "Automatic replies are off")
	def(&o.DateFormat, "Jan 2")
	t := ui.Untrack(c.Theme)
	// The switch, the two dates and the message each mirror their field: the
	// widgets bind the signals, and a change writes the host's field back.
	on := ptrBool(&value.Enabled)
	startAt, endAt := ptrTime(&value.Start), ptrTime(&value.End)
	msg := ptrString(&value.Message)
	root := card()
	root.Children(func() {
		head := kit.Press(ui.ButtonBase().Label(o.Enabled).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(3))).Checked(on))
		headHot := kit.Hover(head)

		head.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, 0.6*unit(headHot.Get())) }, ui.Snappy).Get))
		head.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				// The tile's ink is a plain colour, so it is drawn again as the
				// switch moves rather than bound.
				ui.Dynamic(func() {
					ink := s.Palette.TextMuted
					if on.Get() {
						ink = s.Palette.Warning
					}
					tile("plane-takeoff", ink)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					ui.Text(o.Enabled).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true))
					kit.Muted(func() string {
						if !on.Get() {
							return o.Off
						}
						return fmt.Sprintf(o.Range, startAt.Get().Format(o.DateFormat), endAt.Get().Format(o.DateFormat))
					}).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				})
				track(ui.Box().Style(s.Width(t.Space(9)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Radius(999)), on.Get, headHot)
			})
		})
		kit.Click(head, sound.Toggle, func() {
			on.Set(!on.Peek())
			root.SetChanged()
			kit.Log("OutOfOffice", "toggled", "enabled", on.Peek())
		})
		layout.Collapse(on.Get, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					start := ui.DateInput(startAt).Label(o.Start).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
					glyph("arrow-right", 14).Style(s.TextColor(s.Palette.TextMuted))
					end := ui.DateInput(endAt).Label(o.End).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
					// A range that would end before it starts is pulled the way
					// the date that moved points: the start drags the end with
					// it, the end drags the start.
					start.OnChange(func() {
						if endAt.Peek().Before(startAt.Peek()) {
							endAt.Set(startAt.Peek())
						}
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("OutOfOffice", "dates")
					})
					end.OnChange(func() {
						if endAt.Peek().Before(startAt.Peek()) {
							startAt.Set(endAt.Peek())
						}
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("OutOfOffice", "dates")
					})
				})
				in := ui.TextArea(msg).Placeholder(o.Message).Lines(3, 6).Label(o.Message).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
				in.OnChange(func() {
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("OutOfOffice", "edited", "runes", utf8.RuneCountInString(msg.Peek()))
				})
			})
		})
	})
	return root
}
