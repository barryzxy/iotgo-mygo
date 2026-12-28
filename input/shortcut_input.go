package input

import (
	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShortcutInputOptions 调整 ShortcutInput。
type ShortcutInputOptions struct {
	// Placeholder、Recording、Clear 是三条文案：空闲时脸里的字、录入时脸里的字、
	// 清空键的无障碍名。宿主把 T() 的结果传进来就整套换语言。
	Placeholder, Recording, Clear string
	// NeedMods 是拒绝裸键时顶上那行提示。
	NeedMods string
	// AllowBare 放开不带修饰键的单键（f1、n）。默认关：按 hotkey.EditsField 的
	// 口径，裸键在正在打字的字段上大多会动到内容，录进去等于埋一个冲突。
	AllowBare bool
}

// ShortcutInput 把一串按键录成 "mod+shift+k" 这样的键串，写回宿主的 *keys。
//
// 为什么不用 MyGo 原生的 ui.ShortcutRecorder：它把 Shift+K 这类「只是在打字」的
// 组合一并挡在 recordable 那道闸外，裸键因此永远录不进去（AllowBare 无处落）；
// 它画的是自绘文字而不是 hotkey.Caps 的键帽，清空那颗 ✕ 也不走本库「橡皮擦＝清
// 绑定」的图标语义。脸于是就地画——本包与各 tier 3 包一样只向下够 kit/icon/
// sound/theme/hotkey，不为一个清空键去 import button。
func ShortcutInput(label string, keys *string, o ShortcutInputOptions) ui.Element {
	c := ui.Current()
	if keys == nil {
		panic("input: ShortcutInput needs a keys state")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Press keys"
	}
	if o.Recording == "" {
		o.Recording = "Press keys…"
	}
	if o.Clear == "" {
		o.Clear = "Clear shortcut"
	}
	if o.NeedMods == "" {
		o.NeedMods = "Hold Ctrl, Alt or Shift"
	}
	t := ui.Untrack(c.Theme)
	// 键串住宿主指针里，镜像成信号：视图只装配一轮，脸里那行键帽得现问信号才跟着变。
	sig_keys := ptrString(keys)
	rec := ui.NewSignal(false)
	held := ui.NewSignal[ui.Modifiers](0)
	hint := ui.NewSignal("")
	hover := ui.NewSignal(false)
	// stop 结束录入：键串一个字都没落，所以脸自己就回到原来那一串。
	stop := func() {
		rec.Set(false)
		held.Set(0)
		hint.Set("")
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Role(ui.RoleGroup).Label(label)
	// land 把录到的键串先落回宿主指针，再推 root.SetChanged()：镜像那条 Watch 排在
	// 这一轮返场之后才跑，宿主在自己的 OnChange 里读 *keys 就会慢一拍，所以先 Flush。
	land := func(chord string) {
		sig_keys.Set(chord)
		ui.Flush()
		root.SetChanged()
	}
	face := kit.Press(ui.ButtonBase().Label(label).Style(
		s.Width(s.Fill), s.Gap(t.Space(2)), s.BorderWidth(1),
		s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius),
		s.Background(ui.AnimateColorTo(func() s.Color {
			if rec.Get() {
				return s.Palette.Accent.Alpha(0.08)
			}
			return s.Palette.Background
		}, ui.Snappy).Get),
		s.BorderColor(ui.AnimateColorTo(func() s.Color {
			on, at, note := rec.Get(), hover.Get(), hint.Get()
			switch {
			case note != "":
				return s.Palette.Danger
			case on:
				return t.Accent
			case at:
				return t.Border.Mix(t.Text, 0.25)
			}
			return t.Border
		}, ui.Snappy).Get),
	))
	face.Tooltip(func() string { return hotkey.Tip(label, sig_keys.Get(), hotkey.Auto) })
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		face.OnHover(hover.Set)
		// 焦点走掉（Tab 离开、点了别处）就算录入结束：待键的修饰与提示都不留下。
		face.OnFocus(func(on bool) {
			if !on {
				stop()
			}
		})
		face.OnClick(func() {
			if rec.Peek() {
				return
			}
			hint.Set("")
			held.Set(0)
			rec.Set(true)
			sound.Play(sound.Open)
			face.Focus()
		})
		face.OnKey(func(ev ui.KeyEvent) bool {
			if !rec.Peek() {
				return false
			}
			switch {
			case ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0:
				// 让 Tab 走人：焦点移开的那一条 OnFocus 会把这一趟收掉。
				return false
			case ev.Key == ui.KeyEscape && ev.Mods == 0:
				stop()
				sound.Play(sound.Close)
				return true
			case (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) && ev.Mods == 0:
				land("")
				stop()
				sound.Play(sound.Delete)
				return true
			case ev.Key == ui.KeyUnknown:
				// 只按住了修饰键（或一个键串命名不了的键）：停在待键，把按住的显出来。
				held.Set(ev.Mods & (ui.Ctrl | ui.Alt | ui.Shift | ui.Super))
				hint.Set("")
				return true
			case ev.Repeat:
				return true
			}
			chord, ok := hotkey.Format(ev.Mods, ev.Key, hotkey.Auto)
			switch {
			case !ok:
				held.Set(ev.Mods)
				return true
			case hotkey.IsBare(chord) && !o.AllowBare:
				// 只出提示，不改值：裸键要宿主明确放开才录得进来。
				hint.Set(o.NeedMods)
				sound.Play(sound.Warning)
				return true
			}
			land(chord)
			stop()
			sound.Play(sound.Success)
			kit.Log("ShortcutInput", "record", "keys", chord)
			return true
		})
		face.Children(func() {
			ui.Row().Style(s.Grow(1), s.Align(s.Center)).Children(func() {
				// 脸里的字随状态换，而 Children 的体只跑一轮，所以另起一座 Dynamic 岛。
				// 四个读数先一口气读完再分支：落在哪个分支才读谁，这一趟没读到的那根
				// 信号就订不上，之后怎么写它都不会重画这张脸。
				ui.Dynamic(func() {
					on, hold, note, have := rec.Get(), held.Get(), hint.Get(), sig_keys.Get()
					switch {
					case on && hold != 0:
						hotkey.Caps(hotkey.Mods(hold, hotkey.Auto), hotkey.Options{Variant: hotkey.Filled}).Key("held")
					case note != "":
						// 拒一个键时把话说在脸里：录入态还在，但提示得盖过那行待键的字。
						ui.Text(note).Key("hint").Style(s.SingleLine(true), s.TextColor(s.Palette.Danger))
					case on:
						ui.Text(o.Recording).Key("recording").Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
					case have != "":
						hotkey.Caps(have, hotkey.Options{Variant: hotkey.Filled}).Key("caps")
					default:
						ui.Text(o.Placeholder).Key("empty").Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
					}
				})
			})
			// 橡皮擦只在空闲、有绑定可清、且指针停在脸上时站着：录入态里它是干扰。
			// 三个条件先取成变量再拼：&& 短路会把没读到的那两根信号漏在依赖之外。
			ui.Show(func() bool {
				on, have, at := rec.Get(), sig_keys.Get(), hover.Get()
				return at && !on && have != ""
			}, func() {
				clear := ui.ButtonBase().Key("clear").Label(o.Clear).
					Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
				kit.Arrive(kit.Press(clear), s.Transform{Scale: 0.5}, 0).Children(func() {
					ui.Icon(icon.Must("eraser")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				})
				kit.Click(clear, sound.Close, func() {
					land("")
					kit.Log("ShortcutInput", "cleared", "label", label)
				})
			})
		})
	})
}
