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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleStatus)
	if state == Sending {
		root.Label(o.Sending).Tooltip(o.Sending).Children(func() {
			// 走字的钟：一圈两秒，一直转。
			spin := ui.Loop(2*time.Second, ui.Linear)
			ui.Icon(icon.Must("clock-3")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted)).
				Style(s.Rotate(func() float32 { return 360 * spin.Get() }))
		})
		return root
	}
	root.Label(o.Failed).Children(func() {
		ui.Icon(icon.Must("triangle-alert")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Danger))
		btn := kit.Press(ui.ButtonBase().Label(o.Retry).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.TextColor(s.Palette.
			Danger)))
		btnHot := kit.Hover(btn)
		btn.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.12 * unit(btnHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("rotate-cw")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(o.Retry).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true))
		})
		btn.OnClick(func() {
			retry()
			sound.Play(sound.Send)
			kit.Log("MessageStatus", "retried")
		})
	})
	return root
}
