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
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Role(ui.RoleGroup).Label(label)
	pending := ui.NewSignal[string]("")
	recall := ui.NewSignal(-1)
	if *recall >= len(history) {
		*recall = len(history) - 1
	}
	moved := ui.NewSignal[bool](false)
	blank := strings.TrimSpace(*draft) == ""
	root.Children(func() {
		termChrome(label, fg)
		if len(history) > 0 {
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(o.Height), s.Padding(t.Space(2), 0)).Children(func() {
				for i, k := range history {
					entry := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5), t.Space(3))).Key(i)
					kit.Stagger(root, entry, i).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() { termLine(o.Prompt, o.Prompt+" "+k.Text, fg) })
						if k.Output != "" {
							for j, out := range linesOf(k.Output) {
								ui.Row().Style(s.Width(s.Fill)).Children(func() { termLine(o.Prompt, out, fg) }).Key(j)
							}
						}
					})
				}
			}).Key("history")
		}
		// Keyed: the history appearing must not move the input.
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(fg.Alpha(0.12)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(o.Prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			in := ui.TextInput(draft).Placeholder(o.Placeholder).Style(s.Grow(1), s.Font("monospace"), s.FontSize(t.Rem(0.85))).Label(o.Placeholder)
			in.OnChange(func() {
				root.SetChanged()
			})
			in.OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyEnter && k.Mods == 0:
					if text := strings.TrimSpace(k.Text()); text != "" {
						pending.Set(text)
						k.SetText("")
					}
					return true
				case k.Key == ui.KeyUp && k.Mods == 0 && len(history) > 0:
					if *recall < len(history)-1 {
						*recall++
						moved.Set(true)
						k.SetText(history[len(history)-1-*recall].Text)
					}
					return true
				case k.Key == ui.KeyDown && k.Mods == 0:
					if *recall > 0 {
						*recall--
						moved.Set(true)
						k.SetText(history[len(history)-1-*recall].Text)
					} else if *recall == 0 {
						*recall = -1
						moved.Set(true)
						k.SetText("")
					}
					return true
				}
				return false
			})
			send = kit.Press(ui.ButtonBase().Label(o.Run).Tooltip(o.Run).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(blank)
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(send.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).Children(func() { ui.Icon(icon.Must("play")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		}).Key("prompt")
	})
	if moved.Peek() {
		moved.Set(false)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("CommandLine", "recalled")
	}
	text := pending.Peek()
	pending.Set("")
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
