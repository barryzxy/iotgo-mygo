package code

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	t := ui.Untrack(c.Theme)
	bg, fg := inversePair(t)
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Role(ui.RoleGroup).Label(label)
	// 草稿与历史归宿主：草稿用 Watch 回写，历史用带相等判定的信号
	// （切片不能进 NewSignal），run 时两边一起写。
	draftSig := ui.NewSignal(*draft)
	ui.Watch(draftSig.Get, func(v, _ string) { *draft = v })
	rows := ui.NewSignalFunc(slices.Clone(*history), slices.Equal)
	blank := func() bool { return strings.TrimSpace(draftSig.Get()) == "" }
	// run 是回车与 Run 按钮的同一件事：算一行、追加历史、清草稿。
	run := func(src string) {
		line := REPLLine{In: src}
		v, err := eval(src)
		if err != nil {
			line.Out = o.FormatError(err)
			line.Err = true
		} else {
			line.Out = evalText(v)
		}
		next := append(slices.Clone(rows.Peek()), line)
		*history = next
		rows.Set(next)
		*draft = ""
		draftSig.Set("")
		sound.Play(sound.Send)
		kit.Log("REPL", "ran", "runes", utf8.RuneCountInString(src), "error", line.Err)
	}
	root.Children(func() {
		termChrome(label, fg)
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(o.Height), s.Padding(t.Space(2), 0)).Children(func() {
			// 每追加一行就重建：行数变了，DynamicOn 的键就变了。
			ui.DynamicOn(func() int { return len(rows.Get()) }, func(_ int) {
				// 键是行数：重建时取此刻的一屏就够了。
				for i, l := range rows.Peek() {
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
			})
		}).Key("history")
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(fg.Alpha(0.12)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text("›").Style(s.Font("monospace"), s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			in := ui.TextInput(draftSig).Placeholder(o.Placeholder)
			// OnTextKey 只在 *TextInputElement 上，先挂键再退化成 Element 做样式。
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEnter && k.Mods == 0 {
					if text := strings.TrimSpace(k.Text()); text != "" {
						run(text)
					}
					return true
				}
				return false
			})
			in.Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Grow(1))
			in.Label(o.Placeholder)
			send = kit.Press(ui.ButtonBase().Label(o.Run).Tooltip(o.Run).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(blank)
			sendHot := kit.Hover(send)
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(sendHot.Get()))
			}, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).
				Children(func() {
					ui.Icon(icon.Must("corner-down-left")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
				})
		}).Key("prompt")
	})
	send.OnClick(func() {
		if text := strings.TrimSpace(*draft); text != "" {
			run(text)
		}
	})
	return root, send
}
