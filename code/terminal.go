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
	t := c.Theme()
	size("Terminal", &o.Height, t.Space(60))
	bg, fg := inversePair(t)
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Role(ui.RoleGroup).Label(label)
	state := ui.NewSignal(ui.ListState{FollowEnd: true, FollowAnimation: &ui.Smooth})
	seen := ui.NewSignal[int](len(lines))
	from := seen.Peek()
	seen.Set(len(lines))
	root.Children(func() {
		termChrome(label, fg)
		ui.List(state, len(lines)+1, func(i int) {
			row := ui.Row().Style(s.Width(s.Fill), s.Padding(0, t.Space(3)), s.Gap(t.Space(1.5)))
			if *ui.NewSignal(i >= from) {
				kit.Arrive(row, s.Transform{Y: t.Space(1)}, 0)
			}
			row.Children(func() {
				if i < len(lines) {
					termLine(o.Prompt, lines[i], fg)
					return
				}
				ui.Text(o.Prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
				caret := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Rem(1)), s.Background(fg))
				ph := float64(caret.Loop("blink", time.Second, ui.Linear))
				caret.Style(ui.LiveOpacity(unit(ph < 0.6)))
			})
		}).Style(s.Grow(1), s.Justify(s.End), s.Padding(t.Space(2), 0))
	})
	if len(lines) > from {
		kit.Log("Terminal", "appended", "count", len(lines)-from)
	}
	return root
}

// termLine shows a command after a prompt, else output.
func termLine(prompt, line string, fg s.Color) {
	c := ui.Current()
	t := c.Theme()
	if cmd, ok := strings.CutPrefix(line, prompt+" "); ok {
		ui.Text(prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.NoShrink(true))
		ui.Text(untab(cmd)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
		return
	}
	ui.Text(untab(line)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(fg.Alpha(0.78)), s.Grow(1), s.MinWidth(0))
}
