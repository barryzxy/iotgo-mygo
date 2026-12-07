package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SendState is where an outgoing message stands.
type SendState uint8

// Send states.
const (
	Sending SendState = iota
	Failed
	sendStateCount
)

// MessageStatusOptions name the states and retry.
type MessageStatusOptions struct {
	Sending, Failed, Retry string
}

// MessageStatus shows a sending clock or a failed retry.
func MessageStatus(state SendState, retry func(), o MessageStatusOptions) ui.Element {
	c := ui.Current()
	if state >= sendStateCount || retry == nil {
		panic(fmt.Sprintf("chat: MessageStatus state %d needs a retry func", state))
	}
	def(&o.Sending, "Sending")
	def(&o.Failed, "Failed")
	def(&o.Retry, "Retry")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleStatus)
	if state == Sending {
		root.Label(o.Sending).Tooltip(o.Sending).Children(func() {
			ic := ui.Icon(icon.Must("clock-3")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			ic.Style(s.Rotate(360 * float32(ic.Loop("spin", 2*time.Second, ui.Linear))))
		})
		return root
	}
	root.Label(o.Failed).Children(func() {
		ui.Icon(icon.Must("triangle-alert")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Danger))
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		btn := kit.Press(ui.ButtonBase().Label(o.Retry).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.TextColor(s.Palette.
			Danger)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		btn.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.12 * unit(btn.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("rotate-cw")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Retry).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true))
		})
		btn.OnClick(func() {
			retry()
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("MessageStatus", "retried")
		})
	})
	return root
}
