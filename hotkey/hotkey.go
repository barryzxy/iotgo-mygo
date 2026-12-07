// Package hotkey 提供快捷键字符串的解析、格式化与键帽渲染，是全库快捷键的单一权威实现。
//
// "mod+shift+k" 这类字符串是唯一的存储格式：mod 在 Apple 平台映射 ⌘(ui.Super)，
// 其余平台映射 Ctrl。components 的 Hotkey 系列与 button 的 ShortcutButton 都委托到本包，
// 避免解析规则各写一份。tier 1：只依赖 ui 与标准库，不 import 任何更高层。
package hotkey

import (
	"runtime"
	"strings"
	"sync"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Variant 控制键帽的显示风格。
type Variant int

const (
	// Filled 用半透明背景填充键帽。
	Filled Variant = iota
	// Outlined 绘制键帽边框。
	Outlined
	// Borderless 以纯文字展示，无边框无背景。
	Borderless
)

// Platform 决定 "mod" 键映射到哪个修饰符，以及是否使用 Apple 符号。
type Platform int

const (
	// Auto 按运行设备自动判断（Apple 平台用 ⌘ 等符号）。
	Auto Platform = iota
	// Apple 强制 Apple 风格（⌘ ⌥ ⇧ ⌃）。
	Apple
	// Other 强制非 Apple 风格（Ctrl Alt Shift）。
	Other
)

// Options 配置 Caps 的外观。零值使用 Filled + Auto。
type Options struct {
	// Variant 选择键帽样式。
	Variant Variant
	// Compact 将所有按键合并进一个键帽。
	Compact bool
	// Platform 决定键名风格；Auto 读取当前 OS。
	Platform Platform
	// Color 是键帽文字色，零值沿用主题的次要色。画在实心按钮脸上时
	// 传按钮自己的前景色，否则键帽会沉在底色里看不见。
	Color style.Color
	// FontSize 是键帽字号，零值用 12。角标要贴在控件的角上、不跟标签抢地方，
	// 得比正文小一档；正文 14 时配 10，读得清又不压过名字。
	FontSize float32
	// Tight 去掉键帽自己的内衬与最小宽度，让文字贴住键帽的左上角。
	// 角标已经落在控件的角上，这一圈内衬会把字往标签那边推出去。
	Tight bool
}

// isApple 缓存当前设备是否为 Apple 平台，sync.OnceValue 保证只检测一次。
var isApple = sync.OnceValue(func() bool {
	return runtime.GOOS == "darwin" || runtime.GOOS == "ios"
})

// Caps 将以 "+" 连接的快捷键字符串渲染成键帽行，供组件与示例直接绘制。
func Caps(keys string, p Options) ui.Element {
	c := ui.Current()
	apple := p.Platform == Apple || p.Platform == Auto && isApple()
	parts := orderParts(splitKeys(keys), apple)
	joined := p.Compact || p.Variant == Borderless
	t := c.Theme()
	gap := float32(2)
	if p.Variant == Borderless {
		gap = 6
	}
	root := ui.Row().Style(style.Gap(gap), style.Align(style.Center), style.NoShrink(true))
	root.Children(func() {
		if joined {
			capOf(t, p).Style(style.Gap(4)).Children(func() {
				for i, k := range parts {
					keyOf(i, k, apple)
				}
			})
			return
		}
		for i, k := range parts {
			capOf(t, p).Children(func() { keyOf(i, k, apple) })
		}
	})
	return root
}

// capOf 绘制单个键帽容器，使用主题颜色和圆角。
// 文字色设在容器上，里面的 keyOf 靠继承变色，不要逐段再设一次。
func capOf(t *ui.Theme, p Options) ui.Element {
	fontSize := p.FontSize
	if fontSize == 0 {
		fontSize = 12
	}
	ink := p.Color
	if ink == (style.Color{}) {
		ink = t.TextMuted
	}
	// TODO(mygo 1.0): .Height(fontSize * 1.8) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MinWidth(fontSize * 1.6) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(max(2, t.Radius-2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .FontSize(fontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Row().
		Style(style.Align(style.Center), style.Justify(style.Center), style.Height(fontSize*1.8), style.MinWidth(fontSize*1.6), style.Padding(0, 6, 0, 6), style.Radius(max(2, t.Radius-2)), style.FontSize(fontSize), style.LineHeight(1.1), style.TextColor(ink), style.NoShrink(true))
	switch p.Variant {
	case Outlined:
		// 边框跟着墨色走：控件把 Color 设成自己的前景色时（如实心按钮上的白），
		// 再取主题的 Border 就会在深色脸上画出一条暗边。
		line := p.Color
		if line == (style.Color{}) {
			line = t.Border
		}
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		e.Style(style.BorderWidth(1), style.BorderColor(line))
	case Borderless:
		// TODO(mygo 1.0): .PaddingX is an attribute now: put s.PaddingX(…) in the element's Style, given a signal or a function of the state
		e.Style(style.PaddingX(2))
		if p.Tight {
			// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .PaddingX is an attribute now: put s.PaddingX(…) in the element's Style, given a signal or a function of the state
			e.Style(style.PaddingX(0)).Style(style.MinWidth(0)).Style(style.Justify(style.Start))
		}
	default: // Filled
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		e.Style(style.Background(ink.Alpha(0.07)))
	}
	return e
}

// keyOf 在键帽内绘制单个按键的文字或 Unicode 符号。
// index 用于给同一键帽内的多个按键分配独立 ui.Key，避免状态复用。
func keyOf(index int, key string, apple bool) {
	k := strings.ToLower(key)
	// Apple 平台符号优先；非 Apple 平台使用英文缩写。
	if apple {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if sym, ok := appleSymbols[k]; ok {
			ui.Text(sym).Key(index).Style(style.SingleLine(true))
			return
		}
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if name, ok := plainNames[k]; ok {
		ui.Text(name).Key(index).Style(style.SingleLine(true))
		return
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if uni, ok := unicodeSymbols[k]; ok {
		ui.Text(uni).Key(index).Style(style.SingleLine(true))
		return
	}
	ui.Text(startCase(key)).Key(index).Style(style.SingleLine(true))
}

// appleSymbols 是 Apple 平台专用修饰符符号；仅在 apple=true 时使用。
var appleSymbols = map[string]string{
	"mod":     "⌘",
	"cmd":     "⌘",
	"command": "⌘",
	"alt":     "⌥",
	"option":  "⌥",
	"shift":   "⇧",
	"ctrl":    "⌃",
	"control": "⌃",
	"meta":    "⌘",
}

// plainNames 是跨平台通用的英文缩写名称。
var plainNames = map[string]string{
	"mod":       "Ctrl",
	"ctrl":      "Ctrl",
	"control":   "Ctrl",
	"shift":     "Shift",
	"alt":       "Alt",
	"option":    "Alt",
	"meta":      "Meta",
	"cmd":       "Meta",
	"command":   "Meta",
	"enter":     "↵",
	"backspace": "⌫",
	"delete":    "Del",
	"insert":    "Ins",
	"tab":       "⇥",
	"escape":    "Esc",
	"esc":       "Esc",
	"space":     "Space",
	"home":      "Home",
	"end":       "End",
	"pageup":    "PgUp",
	"pagedown":  "PgDn",
}

// unicodeSymbols 是跨平台画法一致的键：方向键的箭头，与键帽上就印着这个字符的
// 标点。这里漏一个不会报错，只会退回去把键名按首字母大写拼出来，画成
// 「Bracketleft」这样的怪词。
var unicodeSymbols = map[string]string{
	"up":           "↑",
	"down":         "↓",
	"left":         "←",
	"right":        "→",
	"comma":        ",",
	"period":       ".",
	"slash":        "/",
	"semicolon":    ";",
	"minus":        "-",
	"equal":        "+",
	"quote":        "'",
	"backquote":    "`",
	"bracketleft":  "[",
	"bracketright": "]",
	"backslash":    `\`,
}

// splitKeys 把 "mod+shift+k" 拆成 ["mod","shift","k"]。
// "++" 解析为加号键（而非空字符串），多余空格被去除。
func splitKeys(keys string) []string {
	var out []string
	for _, k := range strings.Split(strings.ReplaceAll(keys, "++", "\x00plus\x00"), "+") {
		k = strings.TrimSpace(strings.ReplaceAll(k, "\x00", ""))
		if k == "" {
			continue
		}
		out = append(out, k)
	}
	return out
}

// startCase 把首字母大写，其余不变（如 "enter" → "Enter"）。
func startCase(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// Binding 把 "mod+shift+k" 解析为 (ui.Modifiers, ui.Key, bool)。
// 无法识别时返回 false。mod 在 Apple 平台上对应 ui.Super，其他平台对应 ui.Ctrl。
//
// platform=Auto 时读取当前 OS，调用方无需手动指定。
func Binding(keys string, platform Platform) (ui.Modifiers, ui.Key, bool) {
	apple := platform == Apple || platform == Auto && isApple()
	mods, key, ok := parseHotkey(keys, apple)
	return swapCmd(mods), key, ok
}

// swapCmd 修正浏览器后端在 macOS 上把 Super 报告为 Ctrl 的行为差异。
// 桌面原生模式下此函数不改变任何值，保留以备跨平台场景使用。
func swapCmd(m ui.Modifiers) ui.Modifiers {
	// 仅在 Web 后端（非原生）时才需要交换；桌面模式直接返回。
	if runtime.GOOS != "js" && !isWeb {
		return m
	}
	ctrl, super := m&ui.Ctrl != 0, m&ui.Super != 0
	m &^= ui.Ctrl | ui.Super
	if ctrl {
		m |= ui.Super
	}
	if super {
		m |= ui.Ctrl
	}
	return m
}

// isWeb 由构建标签设置；桌面原生版本始终为 false。
var isWeb = false

// namedKeys 把键名映射为 ui.Key 常量，用于 parseHotkey 解析非字母数字键。
var namedKeys = map[string]ui.Key{
	"enter": ui.KeyEnter, "escape": ui.KeyEscape, "esc": ui.KeyEscape,
	"backspace": ui.KeyBackspace, "tab": ui.KeyTab, "space": ui.KeySpace,
	"delete": ui.KeyDelete, "home": ui.KeyHome, "end": ui.KeyEnd,
	"pageup": ui.KeyPageUp, "pagedown": ui.KeyPageDown,
	"left": ui.KeyLeft, "right": ui.KeyRight, "up": ui.KeyUp, "down": ui.KeyDown,
	"minus": ui.KeyMinus, "equal": ui.KeyEqual,
	"comma": ui.KeyComma, "period": ui.KeyPeriod,
	"slash": ui.KeySlash, "semicolon": ui.KeySemicolon,
	"insert": ui.KeyInsert,
	"quote":  ui.KeyQuote, "backquote": ui.KeyBackquote,
	"bracketleft": ui.KeyBracketLeft, "bracketright": ui.KeyBracketRight,
	"backslash": ui.KeyBackslash,
	"f1":        ui.KeyF1, "f2": ui.KeyF2, "f3": ui.KeyF3, "f4": ui.KeyF4,
	"f5": ui.KeyF5, "f6": ui.KeyF6, "f7": ui.KeyF7, "f8": ui.KeyF8,
	"f9": ui.KeyF9, "f10": ui.KeyF10, "f11": ui.KeyF11, "f12": ui.KeyF12,
}

// parseHotkey 解析已确定 apple 标志的按键字符串，不涉及 swapCmd。
func parseHotkey(keys string, apple bool) (ui.Modifiers, ui.Key, bool) {
	var mods ui.Modifiers
	var key ui.Key
	found := false
	for _, k := range splitKeys(keys) {
		k = strings.ToLower(k)
		switch k {
		case "mod":
			if apple {
				mods |= ui.Super
			} else {
				mods |= ui.Ctrl
			}
		case "ctrl", "control":
			mods |= ui.Ctrl
		case "shift":
			mods |= ui.Shift
		case "alt", "option":
			mods |= ui.Alt
		case "meta", "cmd", "command":
			mods |= ui.Super
		default:
			r := []rune(k)
			switch {
			case len(r) == 1 && r[0] >= 'a' && r[0] <= 'z':
				key = ui.KeyA + ui.Key(r[0]-'a')
			case len(r) == 1 && r[0] >= '0' && r[0] <= '9':
				key = ui.Key0 + ui.Key(r[0]-'0')
			default:
				named, ok := namedKeys[k]
				if !ok {
					return 0, 0, false
				}
				key = named
			}
			found = true
		}
	}
	return mods, key, found
}

// Format 把按下时的 (ui.Modifiers, ui.Key) 格式化为标准字符串（如 "mod+shift+k"）。
// 无法命名时（纯修饰符、未知键）返回 false。platform=Auto 时读取当前 OS。
func Format(mods ui.Modifiers, key ui.Key, platform Platform) (string, bool) {
	apple := platform == Apple || platform == Auto && isApple()
	return formatHotkey(swapCmd(mods), key, apple)
}

// formatHotkey 是 Format 的内部实现，接受已确定的 apple 标志。
func formatHotkey(mods ui.Modifiers, key ui.Key, apple bool) (string, bool) {
	var name string
	switch {
	case key >= ui.KeyA && key <= ui.KeyA+25:
		name = string(rune('a' + key - ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key0+9:
		name = string(rune('0' + key - ui.Key0))
	default:
		for n, k := range namedKeys {
			if k == key && n != "esc" {
				name = n
				break
			}
		}
	}
	if name == "" {
		return "", false
	}
	var parts []string
	cmd, other, otherName := ui.Ctrl, ui.Super, "meta"
	if apple {
		cmd, other, otherName = ui.Super, ui.Ctrl, "ctrl"
	}
	if mods&cmd != 0 {
		parts = append(parts, "mod")
	}
	if mods&other != 0 {
		parts = append(parts, otherName)
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "shift")
	}
	return strings.Join(append(parts, name), "+"), true
}
