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
	c := ui.Current()
	def(&o.Prompt, "$")
	if strings.TrimSpace(title) == "" {
		panic("desktop: TerminalWindow needs a title")
	}
	t := c.Theme()
	bg, fg := s.Palette.Text, s.Palette.Background
	root := window().Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		titleBar(title, true, nil)
		// TODO(mygo 1.0): .MaxHeight(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		view := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(64)), s.Background(bg))
		view.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(3), t.Space(4))).Children(func() {
				for i, line := range lines {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					if cmd, ok := strings.CutPrefix(line, o.Prompt+" "); ok {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.RichText(func() {
							ui.Text(o.Prompt+" ").Style(s.TextColor(s.Palette.Success), s.FontWeight(700))
							ui.Text(cmd).Style(s.TextColor(fg), s.FontWeight(600))
						}).
							Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true))
						continue
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(fg.Alpha(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(line).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.LineHeight(1.5), s.TextColor(fg.Alpha(0.72)), s.Width(s.Fill))
				}
				c.Key("caret")
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
					caret := ui.Box().Size(t.Space(2), t.Space(4))
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
					blink := caret.Loop("blink", 1100*time.Millisecond, ui.Linear)
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					caret.Background(fg.Alpha(unit(blink < 0.5)))
				})
			})
		})
	})
}
