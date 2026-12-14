package input

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerifyFieldOptions 调整 VerifyField。
type VerifyFieldOptions struct {
	// Placeholder、Send 与 Resend 是调用方给的文案；倒计时留空按 3 秒。
	Placeholder, Send, Resend string
	Countdown                 time.Duration
}

// VerifyField 把填写格与一颗带倒计时的发送按钮配在一起。
func VerifyField(label string, code *string, o VerifyFieldOptions) ui.Element {
	c := ui.Current()
	if code == nil {
		panic("input: VerifyField needs a code")
	}
	if o.Send == "" {
		o.Send = "Send code"
	}
	if o.Resend == "" {
		o.Resend = "Resend in"
	}
	if o.Countdown == 0 {
		o.Countdown = 3 * time.Second
	}
	if o.Countdown < 0 {
		panic("input: VerifyField countdown must be positive")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	sent := ui.NewSignal[bool](false)
	secs := ui.NewSignal[int](0)
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			sig_code := ptrString(code)
			in := ui.TextInput(sig_code)
			in.Placeholder(o.Placeholder)
			in.Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			wireChanged(root, in, nil)
			// 倒计时是一个只在跑着时才显示的分支，所以定时器只装填一次，
			// 在它跑完或字段离场时取消；旧代码是靠每帧重算截止时间
			// 来拿到那一拍的。
			ui.Show(sent, func() {
				every(time.Second, func() bool {
					left := secs.Peek() - 1
					secs.Set(left)
					if left <= 0 {
						sent.Set(false)
						return false
					}
					return true
				})
			})
			text := func() string {
				if sent.Get() {
					return fmt.Sprintf("%s %ds", o.Resend, secs.Get())
				}
				return o.Send
			}
			button := ui.ButtonBase()
			button.Label(text)
			button.Disabled(sent)
			button.Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))
			kit.Press(button).Children(func() { ui.Text(text).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{}) })
			kit.Click(button, sound.Send, func() {
				secs.Set(int(math.Ceil(o.Countdown.Seconds())))
				sent.Set(true)
				root.SetChanged()
				kit.Log("VerifyField", "sent")
			})
		})
	})
}
