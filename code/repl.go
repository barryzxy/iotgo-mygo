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
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() string { return "" })
	root.Children(func() {
		termChrome(label, fg)
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(o.Height), s.Padding(t.Space(2), 0)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, l := range *history {
				entry := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5), t.Space(3))).Key(i)
				kit.Stagger(root, entry, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(fg.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("> "+l.In).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(fg.Alpha(0.7)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					out := ui.Text("= "+l.Out).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold))
					if l.Err {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						out.Style(s.TextColor(s.Palette.Danger))
					} else {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						out.Style(s.TextColor(s.Palette.Success))
					}
				})
			}
		}).Key("history")
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(fg.Alpha(0.12)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("›").Style(s.Font("monospace"), s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInput(draft).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Grow(1))
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEnter {
					*pending = strings.TrimSpace(k.Text())
					k.SetText("")
					return true
				}
				return false
			})
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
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
	if *pending != "" {
		run(*pending)
		*pending = ""
	}
	send.OnClick(func() {
		if strings.TrimSpace(*draft) != "" {
			run(strings.TrimSpace(*draft))
			*draft = ""
		}
	})
	return root, send
}
