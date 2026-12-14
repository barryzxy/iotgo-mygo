package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextFieldOptions 调整 TextField。
type TextFieldOptions struct {
	// Placeholder 与 Help 是调用方给的文案。
	Placeholder, Help string
	// Error 是那句校验消息，值没问题时为空。1.0 的视图只跑一趟，
	// 所以消息透过函数来读，好跟着应用走。
	Error func() string
	// LeadingIcon 是字段内部的 kebab 图标名。
	LeadingIcon string
	// Buffer 代替 value 就地编辑带下标的文本。
	Buffer *ui.TextBuffer
	// ReadOnly 让文本仍然可选中、可复制，但改不动。
	ReadOnly bool
}

// heldText 读一个可能没给的选项。
func heldText(get func() string) string {
	if get == nil {
		return ""
	}
	return get()
}

// TextField 是带标题的输入框，出错时抖一下。
func TextField(label string, value *string, o TextFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil && o.Buffer == nil || value != nil && o.Buffer != nil {
		panic("input: TextField needs exactly one of a value and a Buffer")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		field := ui.Row()
		focused := ui.NewSignal[bool](false)
		field.Children(func() {
			if o.LeadingIcon != "" {
				ui.Icon(icon.Must(o.LeadingIcon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			}
			var input *ui.TextInputElement
			if o.Buffer != nil {
				input = ui.TextInputBufferBase(o.Buffer)
			} else {
				input = ui.TextInputBase(ptrString(value))
			}
			input.Style(s.Grow(1))
			input.Placeholder(o.Placeholder)
			if o.ReadOnly {
				input.ReadOnly(true)
				input.Style(s.TextColor(s.Palette.TextMuted))
			}
			input.OnFocus(func(on bool) { focused.Set(on) })
			wireChanged(root, input, nil)
		})
		// 边框是字段自己的状态，所以它是随焦点动的绑定，
		// 而不是选定了就不再改的颜色。
		field.Style(s.Width(s.Fill)).Style(s.Align(s.Center)).Style(s.Gap(t.Space(2))).Style(s.Padding(t.Space(2), t.Space(3))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background))
		field.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
			if heldText(o.Error) != "" {
				return s.Palette.Danger
			}
			if focused.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}, ui.Snappy).Get))
		// 消息与帮助共用一个槽位，由应用的校验来挪动，所以那个分支和它的文字
		// 都是现读的。
		ui.Show(func() bool { return heldText(o.Error) != "" }, func() {
			err := ui.Text(func() string { return heldText(o.Error) })
			err.Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85)))
			// 抖动是一个动画值，错误文字就拿它做成，所以它随消息的出现而播放；
			// 旧的每帧 Run 计数撑不过只跑一次的视图。
			shake := ui.Keyframes([]ui.Keyframe{
				{Value: 0}, {At: 50 * time.Millisecond, Value: -4}, {At: 100 * time.Millisecond, Value: 4},
				{At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
			})
			err.Style(s.X(shake.Get))
		}, func() {
			if o.Help == "" {
				return
			}
			kit.Muted(o.Help).Style(s.FontSize(t.Rem(0.85)))
		})
	})
}
