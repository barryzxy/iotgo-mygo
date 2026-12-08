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

// REPLLine is one evaluated input and its result.
type REPLLine struct {
	In, Out string
	Err     bool
}

// REPLOptions are the copy knobs of REPL.
type REPLOptions struct {
	Placeholder, Run string
	FormatError      func(err error) string
	// Height caps the history; zero gives the default.
	Height float32
}

// REPL evaluates arithmetic in a terminal with history; cue Send.
func REPL(label string, history *[]REPLLine, draft *string, o REPLOptions) (root, send ui.Element) {
	c := ui.Current()
	if label == "" || history == nil || draft == nil {
		panic(fmt.Sprintf("code: REPL %q needs a label and bound values", label))
	}
	def(&o.Placeholder, "1 + 2 * 3")
	def(&o.Run, "Run")
	if o.FormatError == nil {
		o.FormatError = func(err error) string { return "error: " + err.Error() }
	}
	size("REPL", &o.Height, t40())
	t := c.Theme()
	bg, fg := inversePair(t)
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Role(ui.RoleGroup).Label(label)
	pending := ui.NewSignal[string]("")
	root.Children(func() {
		termChrome(label, fg)
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(o.Height), s.Padding(t.Space(2), 0)).Children(func() {
			for i, l := range *history {
				entry := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5), t.Space(3))).Key(i)
				kit.Stagger(root, entry, i).Children(func() {
					ui.Text("> "+l.In).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(fg.Alpha(0.7)))
					out := ui.Text("= "+l.Out).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold))
					if l.Err {
						out.Style(s.TextColor(s.Palette.Danger))
					} else {
						out.Style(s.TextColor(s.Palette.Success))
					}
				})
			}
		}).Key("history")
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(fg.Alpha(0.12)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text("›").Style(s.Font("monospace"), s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			in := ui.TextInput(draft).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Grow(1))
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEnter {
					pending.Set(strings.TrimSpace(k.Text()))
					k.SetText("")
					return true
				}
				return false
			})
			in.OnChange(func() {
				root.SetChanged()
			})
			send = kit.Press(ui.ButtonBase().Label(o.Run).Tooltip(o.Run).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).
				Disabled(strings.TrimSpace(*draft) == "")
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(send.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).
				Children(func() {
					ui.Icon(icon.Must("corner-down-left")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
				})
		}).Key("prompt")
	})
	run := func(src string) {
		line := REPLLine{In: src}
		v, err := eval(src)
		if err != nil {
			line.Out = o.FormatError(err)
			line.Err = true
		} else {
			line.Out = evalText(v)
		}
		*history = append(*history, line)
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("REPL", "ran", "runes", utf8.RuneCountInString(src), "error", line.Err)
	}
	if pending.Peek() != "" {
		run(pending.Peek())
		pending.Set("")
	}
	send.OnClick(func() {
		if strings.TrimSpace(*draft) != "" {
			run(strings.TrimSpace(*draft))
			*draft = ""
		}
	})
	return root, send
}
