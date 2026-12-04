// Package components 提供纯 MyGo 原生实现的通用组件，不依赖 Onevra、Lobe 或任何业务库。
//
// 所有函数接收 *ui.Context 作为首参，在每帧 build pass 里调用，返回 ui.Element。
// 返回元素只在当前构建轮有效，禁止跨帧保存。持久状态放调用方的模型字段、ui.Handle
// 或 ui.Local，本包不维护任何全局状态。
//
// 主题：颜色、圆角、间距一律读 c.Theme()（ui.Theme）。本包不调用 SetTheme，不硬编码
// hex 色值。图标通过 *ui.SVG 参数注入，不捆绑图标库。
//
// 无障碍：所有交互控件必须携带可访问名称（Label/Tooltip）。Hotkey 组件使用文字键名，
// 不依赖图标库，确保跨平台可读。
package components

import (
	"runtime"
	"strings"
	"sync"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// HotkeyVariant 控制键帽的显示风格。
type HotkeyVariant int

const (
	// HotkeyFilled 用半透明背景填充键帽。
	HotkeyFilled HotkeyVariant = iota
	// HotkeyOutlined 绘制键帽边框。
	HotkeyOutlined
	// HotkeyBorderless 以纯文字展示，无边框无背景。
	HotkeyBorderless
)

// HotkeyPlatform 决定 "mod" 键映射到哪个修饰符，以及是否使用 Apple 符号。
type HotkeyPlatform int

const (
	// HotkeyAuto 按运行设备自动判断（Apple 平台用 ⌘ 等符号）。
	HotkeyAuto HotkeyPlatform = iota
	// HotkeyApple 强制 Apple 风格（⌘ ⌥ ⇧ ⌃）。
	HotkeyApple
	// HotkeyOther 强制非 Apple 风格（Ctrl Alt Shift）。
	HotkeyOther
)

// HotkeyOptions 配置 Hotkey 的外观。零值使用 HotkeyFilled + HotkeyAuto。
type HotkeyOptions struct {
	// Variant 选择键帽样式。
	Variant HotkeyVariant
	// Compact 将所有按键合并进一个键帽。
	Compact bool
	// Platform 决定键名风格；HotkeyAuto 读取当前 OS。
	Platform HotkeyPlatform
}

// isApple 缓存当前设备是否为 Apple 平台，sync.OnceValue 保证只检测一次。
var isApple = sync.OnceValue(func() bool {
	return runtime.GOOS == "darwin" || runtime.GOOS == "ios"
})

// Hotkey 将以 "+" 连接的快捷键字符串（如 "mod+shift+k"）渲染成键帽行。
// mod 在 Apple 设备上显示 ⌘ 并映射为 ui.Super，其他设备显示 Ctrl 并映射为 ui.Ctrl。
// 键帽只使用文字和 Unicode 符号，不依赖图标库。
//
// 返回的 ui.Row 元素只在当前构建轮有效。
func Hotkey(c *ui.Context, keys string, p HotkeyOptions) ui.Element {
	apple := p.Platform == HotkeyApple || p.Platform == HotkeyAuto && isApple()
	parts := splitKeys(keys)
	joined := p.Compact || p.Variant == HotkeyBorderless
	t := c.Theme()
	gap := float32(2)
	if p.Variant == HotkeyBorderless {
		gap = 6
	}
	root := ui.Row(c).Gap(gap).AlignItems(ui.Center).Shrink(0)
	root.Children(func() {
		if joined {
			hotkeyCap(c, t, p.Variant).Gap(4).Children(func() {
				for i, k := range parts {
					hotkeyKey(c, i, k, apple)
				}
			})
			return
		}
		for i, k := range parts {
			hotkeyCap(c, t, p.Variant).Children(func() { hotkeyKey(c, i, k, apple) })
		}
	})
	return root
}

// hotkeyCap 绘制单个键帽容器，使用主题颜色和圆角。
func hotkeyCap(c *ui.Context, t *ui.Theme, v HotkeyVariant) ui.Element {
	const fontSize = float32(12)
	e := ui.Row(c).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Height(fontSize * 1.8).
		MinWidth(fontSize * 1.6).
		PaddingX(6).
		Radius(max(2, t.Radius-2)).
		FontSize(fontSize).
		LineHeight(1.1).
		TextColor(t.TextMuted).
		Shrink(0)
	switch v {
	case HotkeyOutlined:
		e.Border(1, t.Border)
	case HotkeyBorderless:
		e.PaddingX(2)
	default: // HotkeyFilled
		e.Background(t.Text.Alpha(0.07))
	}
	return e
}

// hotkeyKey 在键帽内绘制单个按键的文字或 Unicode 符号。
// index 用于给同一键帽内的多个按键分配独立 ui.Key，避免状态复用。
func hotkeyKey(c *ui.Context, index int, key string, apple bool) {
	k := strings.ToLower(key)
	// Apple 平台符号优先；非 Apple 平台使用英文缩写。
	if apple {
		if sym, ok := appleSymbols[k]; ok {
			ui.Text(c.Key(index), sym).SingleLine()
			return
		}
	}
	if name, ok := plainNames[k]; ok {
		ui.Text(c.Key(index), name).SingleLine()
		return
	}
	if uni, ok := unicodeSymbols[k]; ok {
		ui.Text(c.Key(index), uni).SingleLine()
		return
	}
	ui.Text(c.Key(index), startCase(key)).SingleLine()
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
	"tab":       "⇥",
	"escape":    "Esc",
	"esc":       "Esc",
	"space":     "Space",
	"home":      "Home",
	"end":       "End",
	"pageup":    "PgUp",
	"pagedown":  "PgDn",
}

// unicodeSymbols 是方向键的 Unicode 表示，跨平台通用。
var unicodeSymbols = map[string]string{
	"up":        "↑",
	"down":      "↓",
	"left":      "←",
	"right":     "→",
	"comma":     ",",
	"period":    ".",
	"slash":     "/",
	"semicolon": ";",
	"minus":     "-",
	"equal":     "+",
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

// HotkeyBinding 把 "mod+shift+k" 解析为 (ui.Modifiers, ui.Key, bool)。
// 无法识别时返回 false。mod 在 Apple 平台上对应 ui.Super，其他平台对应 ui.Ctrl。
//
// platform=HotkeyAuto 时读取当前 OS，调用方无需手动指定。
func HotkeyBinding(keys string, platform HotkeyPlatform) (ui.Modifiers, ui.Key, bool) {
	apple := platform == HotkeyApple || platform == HotkeyAuto && isApple()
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
	"f1": ui.KeyF1, "f2": ui.KeyF2, "f3": ui.KeyF3, "f4": ui.KeyF4,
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

// FormatHotkey 把按下时的 (ui.Modifiers, ui.Key) 格式化为 Hotkey 接受的标准字符串（如 "mod+shift+k"）。
// 无法命名时（纯修饰符、未知键）返回 false。
//
// platform=HotkeyAuto 时读取当前 OS。
func FormatHotkey(mods ui.Modifiers, key ui.Key, platform HotkeyPlatform) (string, bool) {
	apple := platform == HotkeyApple || platform == HotkeyAuto && isApple()
	return formatHotkey(swapCmd(mods), key, apple)
}

// formatHotkey 是 FormatHotkey 的内部实现，接受已确定的 apple 标志。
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
