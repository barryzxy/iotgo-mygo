package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextAreaOptions 调整 TextArea。
type TextAreaOptions struct {
	// MinLines and MaxLines 限制 高度; zero is 3-8。
	MinLines, MaxLines int
	Placeholder        string
	// Buffer 编辑lines in place of value。
	Buffer *ui.TextBuffer
	// ReadOnly 保持 the 行 selectable and copyable but out of reach, the same。
	// 安静 face TextInput gives a 字段 you cannot type in。
	ReadOnly bool
}

// 说明：TextArea grows with its lines and transitions height。
//
// 交回的是 *ui.TextAreaElement 这张元素面，与 TextInput 同一口径：
// TrackLines（读滚动位与行位）、TextRanges（放查找高亮）、SetTextSelection
// （把视图带到某一行）只长在这上面，收进 ui.Element 就把它们锁在了库里。
// Element 是内嵌字段，所以既有调用点链在后面的 Style/Key/Label/TrackScroll
// 一环不少，返回值照旧是 ui.Element，签名变更不打断它们。
func TextArea(value *string, o TextAreaOptions) *ui.TextAreaElement {
	c := ui.Current()
	if value == nil && o.Buffer == nil || value != nil && o.Buffer != nil {
		panic("input: TextArea needs exactly one of a value and a Buffer")
	}
	if o.MinLines == 0 && o.MaxLines == 0 {
		o.MinLines, o.MaxLines = 3, 8
	}
	if o.MinLines <= 0 || o.MaxLines < o.MinLines {
		panic("input: TextArea needs valid line bounds")
	}
	t := ui.Untrack(c.Theme)
	var raw *ui.TextAreaElement
	if o.Buffer != nil {
		raw = ui.TextAreaBuffer(o.Buffer)
	} else {
		sig_value := ptrString(value)
		raw = ui.TextArea(sig_value)
		// 与 TextInput 同一口径：宿主的 OnChange 要读到刚敲的字（见 flushPtr）。
		flushPtr(raw.Element, value, sig_value)
	}
	// 底色取主题读出来的那份，不取 s.Palette.Background：Color.Mix 把 palette 引用
	// 当黑色参与混合（文档写明「a color of Palette mixes as black: resolve it
	// first」），于是只读框的底色混成了纯黑，浅色主题下也黑——而样式自己会解析
	// palette，所以不走 Mix 的非只读分支看不出问题。
	background := t.Background
	if o.ReadOnly {
		// 不能输入的格子保持安静：底色压一格，与 TextInput 同一口径。
		background = background.Mix(t.Text, 0.04)
	}
	raw.Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	raw.ReadOnly(o.ReadOnly)
	if o.ReadOnly {
		raw.Style(s.TextColor(s.Palette.TextMuted))
	}
	raw.Lines(o.MinLines, o.MaxLines)
	raw.Placeholder(o.Placeholder)
	raw.Style(ui.Animate(&ui.Transition{Size: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}))
	raw.OnChange(func() {
		sound.Play(sound.Tick)
	})
	return raw
}
