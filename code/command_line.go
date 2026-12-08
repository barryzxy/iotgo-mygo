package code

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	t := ui.Untrack(c.Theme)
	size("CommandLine", &o.Height, t.Space(48))
	bg, fg := inversePair(t)
	root = ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(bg), s.TextColor(fg), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Role(ui.RoleGroup).Label(label)
	// 草稿归宿主：输入框绑信号，Watch 把每次编辑搬回 *draft。
	draftSig := ui.NewSignal(*draft)
	ui.Watch(draftSig.Get, func(v, _ string) { *draft = v })
	blank := func() bool { return strings.TrimSpace(draftSig.Get()) == "" }
	// 回看点：-1 表示不在历史里，0 是最旧的一条。
	recall := ui.NewSignal(-1)
	// recallTo 把第 at 条历史或空行送进输入框；提示音只响一次，所以放在这里。
	recallTo := func(k ui.TextKey, at int) {
		recall.Set(at)
		if at < 0 {
			k.SetText("")
		} else {
			k.SetText(history[len(history)-1-at].Text)
		}
		sound.Play(sound.Tick)
		kit.Log("CommandLine", "recalled")
	}
	// run 是回车与 Run 按钮的同一件事：清回看点、清草稿、交给宿主。
	run := func(cmd string) {
		recall.Set(-1)
		*draft = ""
		draftSig.Set("")
		onRun(cmd)
		sound.Play(sound.Send)
		kit.Log("CommandLine", "ran", "runes", utf8.RuneCountInString(cmd))
	}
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
		// 输入行不随历史出现而挪位，它在这一层总是最后一个。
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(fg.Alpha(0.12)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(o.Prompt).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			in := ui.TextInput(draftSig).Placeholder(o.Placeholder)
			// OnTextKey 只在 *TextInputElement 上，先挂键再退化成 Element 做样式。
			in.OnTextKey(func(k ui.TextKey) bool {
				switch {
				case k.Key == ui.KeyEnter && k.Mods == 0:
					if text := strings.TrimSpace(k.Text()); text != "" {
						run(text)
					}
					return true
				case k.Key == ui.KeyUp && k.Mods == 0 && len(history) > 0:
					if at := recall.Peek(); at < len(history)-1 {
						recallTo(k, at+1)
					}
					return true
				case k.Key == ui.KeyDown && k.Mods == 0:
					if at := recall.Peek(); at > 0 {
						recallTo(k, at-1)
					} else if at == 0 {
						recallTo(k, -1)
					}
					return true
				}
				return false
			})
			in.Style(s.Grow(1), s.Font("monospace"), s.FontSize(t.Rem(0.85))).Label(o.Placeholder)
			send = kit.Press(ui.ButtonBase().Label(o.Run).Tooltip(o.Run).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(blank)
			sendHot := kit.Hover(send)
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(sendHot.Get()))
			}, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).Children(func() { ui.Icon(icon.Must("play")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		}).Key("prompt")
	})
	// 点击发生在同一轮里信号已同步：*draft 读到的就是输入框此刻的内容。
	send.OnClick(func() {
		if text := strings.TrimSpace(*draft); text != "" {
			run(text)
		}
	})
	return root, send
}
