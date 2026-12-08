package desktop

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TerminalWindowOptions set the prompt that marks typed lines.
type TerminalWindowOptions struct{ Prompt string }

// TerminalWindow is a terminal window with a blinking caret.
func TerminalWindow(title string, lines []string, o TerminalWindowOptions) ui.Element {
	def(&o.Prompt, "$")
	if strings.TrimSpace(title) == "" {
		panic("desktop: TerminalWindow needs a title")
	}
	t := theme()
	bg, fg := t.Text, t.Background
	root := window().Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		titleBar(title, true, nil)
		view := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(64)), s.Background(bg))
		view.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(3), t.Space(4))).Children(func() {
				for i, line := range lines {
					if cmd, ok := strings.CutPrefix(line, o.Prompt+" "); ok {
						ui.RichText(func() {
							ui.Text(o.Prompt+" ").Style(s.TextColor(t.Success), s.FontWeight(700))
							ui.Text(cmd).Style(s.TextColor(fg), s.FontWeight(600))
						}).
							Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true)).Key(i)
						continue
					}
					ui.Text(line).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.LineHeight(1.5), s.TextColor(fg.Alpha(0.72)), s.Width(s.Fill)).Key(i)
				}
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Text(o.Prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(t.Success))
					caret := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(4)))
					// 闪烁交给一条循环动画：光标每帧读它的相位，半周之后翻面。
					blink := ui.Loop(1100*time.Millisecond, ui.Linear)
					caret.Style(s.Background(func() s.Color { return fg.Alpha(unit(blink.Get() < 0.5)) }))
				}).Key("caret")
			})
		})
	})
}
