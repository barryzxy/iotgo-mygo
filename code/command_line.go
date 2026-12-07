package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Command is one ran command and its output.
type Command struct {
	Text, Output string
}

// CommandLineOptions tune a CommandLine.
type CommandLineOptions struct {
	// Height of the output; zero gives the default.
	Height      float32
	Prompt      string
	Placeholder string
	Run         string
}

// CommandLine is a prompt input with history and output rows.
func CommandLine(label string, history []Command, draft *string, onRun func(cmd string), o CommandLineOptions) (root, send ui.Element) {
	c := ui.Current()
	if label == "" || draft == nil || onRun == nil {
		panic(fmt.Sprintf("code: CommandLine %q needs a label, a draft and a run func", label))
	}
	for _, k := range history {
		if k.Text == "" {
			panic(fmt.Sprintf("code: CommandLine %q history needs commands", label))
		}
	}
	def(&o.Prompt, "$")
	def(&o.Placeholder, "Run a command")
	def(&o.Run, "Run")
	t := c.Theme()
	size("CommandLine", &o.Height, t.Space(48))
	bg, fg := inversePair(t)
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() string { return "" })
	recall := ui.Local(root, "recall", func() int { return -1 })
	if *recall >= len(history) {
		*recall = len(history) - 1
	}
	moved := ui.Local(root, "moved", func() bool { return false })
	blank := strings.TrimSpace(*draft) == ""
	root.Children(func() {
		termChrome(label, fg)
		if len(history) > 0 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("history")
			// TODO(mygo 1.0): .MaxHeight(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(o.Height), s.Padding(t.Space(2), 0)).Children(func() {
				for i, k := range history {
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					entry := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5), t.Space(3)))
					kit.Stagger(root, entry, i).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() { termLine(o.Prompt, o.Prompt+" "+k.Text, fg) })
						if k.Output != "" {
							// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
							for j, out := range linesOf(k.Output) {
								c.Key(j)
								ui.Row().Style(s.Width(s.Fill)).Children(func() { termLine(o.Prompt, out, fg) })
							}
						}
					})
				}
			})
		}
		// Keyed: the history appearing must not move the input.
		c.Key("prompt")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .BorderColor(fg.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(fg.Alpha(0.12)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInput(draft).Placeholder(o.Placeholder).Style(s.Grow(1), s.Font("monospace"), s.FontSize(t.Rem(0.85))).Label(o.Placeholder)
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if in.Changed() {
				root.SetChanged()
			}
			in.OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyEnter && k.Mods == 0:
					if text := strings.TrimSpace(k.Text()); text != "" {
						*pending = text
						k.SetText("")
					}
					return true
				case k.Key == ui.KeyUp && k.Mods == 0 && len(history) > 0:
					if *recall < len(history)-1 {
						*recall++
						*moved = true
						k.SetText(history[len(history)-1-*recall].Text)
					}
					return true
				case k.Key == ui.KeyDown && k.Mods == 0:
					if *recall > 0 {
						*recall--
						*moved = true
						k.SetText(history[len(history)-1-*recall].Text)
					} else if *recall == 0 {
						*recall = -1
						*moved = true
						k.SetText("")
					}
					return true
				}
				return false
			})
			send = kit.Press(ui.ButtonBase().Label(o.Run).Tooltip(o.Run).Size(t.Space(7), t.Space(7)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(blank)
			send.Background(send.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(send.Hovered())), ui.Snappy)).
				TextColor(s.Palette.AccentText).Children(func() { ui.Icon(icon.Must("play")).Size(theme.IconSizePx, theme.IconSizePx) })
		})
	})
	if *moved {
		*moved = false
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("CommandLine", "recalled")
	}
	text := *pending
	*pending = ""
	if text == "" && !blank && send.Clicked() {
		text = strings.TrimSpace(*draft)
		*draft = ""
	}
	if text != "" {
		*recall = -1
		onRun(text)
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("CommandLine", "ran", "runes", utf8.RuneCountInString(text))
	}
	return root, send
}
