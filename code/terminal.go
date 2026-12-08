package code

import (
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TerminalOptions tune a Terminal.
type TerminalOptions struct {
	// Height of the view; zero gives the default.
	Height float32
	Prompt string
}

// Terminal shows output under a title bar and blinking prompt.
func Terminal(label string, lines []string, o TerminalOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("code: Terminal needs a label")
	}
	def(&o.Prompt, "$")
	t := ui.Untrack(c.Theme)
	size("Terminal", &o.Height, t.Space(60))
	bg, fg := inversePair(t)
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Role(ui.RoleGroup).Label(label)
	// 光标那一行也是列表的一行：把输出与提示合成一批可滚动的行，
	// 列表自己跟住末尾，追加时平滑滑过去。
	type termRow struct {
		Text   string
		Prompt bool
		At     int
	}
	rows := make([]termRow, 0, len(lines)+1)
	for i, line := range lines {
		rows = append(rows, termRow{Text: line, At: i})
	}
	rows = append(rows, termRow{Prompt: true, At: len(lines)})
	// 光标呼吸用循环动画值，透明度交给 LiveOpacity 在绘制时算。
	blink := ui.Loop(time.Second, ui.Linear)
	root.Children(func() {
		termChrome(label, fg)
		ui.List(rows, func(r termRow) int { return r.At }, func(r termRow, _ ui.ListRow) {
			row := ui.Row().Style(s.Width(s.Fill), s.Padding(0, t.Space(3)), s.Gap(t.Space(1.5)))
			row.Children(func() {
				if !r.Prompt {
					termLine(o.Prompt, r.Text, fg)
					return
				}
				ui.Text(o.Prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
				caret := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Rem(1)), s.Background(fg))
				caret.Style(ui.LiveOpacity(func() float32 {
					if blink.Get() < 0.6 {
						return 1
					}
					return 0
				}))
			})
		}).FollowEnd().FollowAnimation(ui.Smooth).Style(s.Grow(1), s.Justify(s.End), s.Padding(t.Space(2), 0))
	})
	return root
}

// termLine shows a command after a prompt, else output.
func termLine(prompt, line string, fg s.Color) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if cmd, ok := strings.CutPrefix(line, prompt+" "); ok {
		ui.Text(prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.NoShrink(true))
		ui.Text(untab(cmd)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
		return
	}
	ui.Text(untab(line)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(fg.Alpha(0.78)), s.Grow(1), s.MinWidth(0))
}
