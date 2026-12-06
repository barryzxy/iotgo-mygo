package hotkey

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// Shape 是键形，决定一个快捷键画在哪里：单键进控件脸，组合键走悬浮。
// 全库的分档判定只有这一处，组件不得自己数加号。
type Shape uint8

const (
	// ShapeNone 是空串或解析不出键：不显示，也不占用按键。
	ShapeNone Shape = iota
	// ShapeBare 是无修饰的单键（f1、1、n）。一个键帽约二十 DIP，放得进按钮脸。
	ShapeBare
	// ShapeChord 是带修饰的组合键（mod+s、mod+shift+k）。三五个键帽近一百 DIP，
	// 塞进脸会撑破工具条的等高契约，只走 tooltip 与悬浮揭示。
	ShapeChord
)

// Kind 判定键串的键形。Auto 平台足够：mod 展开成 Ctrl 还是 ⌘ 不改变键形。
func Kind(keys string) Shape {
	mods, _, ok := Binding(keys, Auto)
	switch {
	case !ok:
		return ShapeNone
	case mods == 0:
		return ShapeBare
	default:
		return ShapeChord
	}
}

// IsBare 报告键串是否为无修饰单键。裸键的派发要额外的文本焦点守卫，见 Bindings。
func IsBare(keys string) bool { return Kind(keys) == ShapeBare }

// EditsField 报告一个裸键落在「正在打字」的焦点上时，会不会动到那个字段。
//
// Context.FocusTakesText 是 Web 那条「单键快捷键要让路」的闸，可它只看焦点吃不吃
// 得下文本，不看按下的是哪个键：F1 既写不进内容也挪不动光标，却照样被让掉——为了一
// 台输入框把整个窗口的功能键关掉，界面上还看不出原因。所以派发前先问这一句。
//
// 只有功能键与 Insert 是让路的例外：它们只发命令。其余一律让，宁可动作不触发——
// 字母数字标点会写进内容，方向键与 Home/End 会挪光标，回车会提交，空格会被当字打，
// Escape 与退格删除可能正被输入法或字段自己用着。拿不准的键按会让路处理：误触一次
// 动作比丢一个字符好查。
func EditsField(key ui.Key) bool {
	switch {
	case key >= ui.KeyF1 && key <= ui.KeyF12, key == ui.KeyInsert:
		return false
	}
	return true
}

// Plain 把键串渲染成一行纯文本（Other 上 "Ctrl+Shift+K"，Apple 上 "⇧⌘K"），
// 给 tooltip、无障碍名与日志用。键帽渲染走 Caps，两者读同一份名字表。
func Plain(keys string, platform Platform) string {
	apple := platform == Apple || platform == Auto && isApple()
	parts := orderParts(splitKeys(keys), apple)
	out := make([]string, 0, len(parts))
	for _, k := range parts {
		k = strings.ToLower(k)
		if apple {
			if sym, ok := appleSymbols[k]; ok {
				out = append(out, sym)
				continue
			}
		}
		if name, ok := plainNames[k]; ok {
			out = append(out, name)
			continue
		}
		if sym, ok := unicodeSymbols[k]; ok {
			out = append(out, sym)
			continue
		}
		out = append(out, startCase(k))
	}
	// macOS 的惯例是符号连写 ⌥⌘R，其他平台用加号分隔 Ctrl+Alt+R。
	if apple {
		return strings.Join(out, "")
	}
	return strings.Join(out, "+")
}

// Tip 把动作名与键串拼成一行 tooltip（「保存 (Ctrl+S)」）。没录键时只给动作名：
// 控件自己拼一遍就会与 Bindings 的清单各说一套，改键时总有一处落后。
func Tip(label, keys string, platform Platform) string {
	shown := Plain(keys, platform)
	switch {
	case shown == "":
		return label
	case label == "":
		return shown
	default:
		return label + " (" + shown + ")"
	}
}

// partRank 是修饰符在该平台书写次序里的位次；普通键一律排到最后。
// Other 上 mod 就是 Ctrl，与 ctrl 同格；cmd 才是排在末端的 Meta。
func partRank(name string, apple bool) int {
	switch name {
	case "ctrl", "control":
		return 0
	case "mod":
		if apple {
			return 3
		}
		return 0
	case "alt", "option":
		return 1
	case "shift":
		return 2
	case "cmd", "command", "meta":
		if apple {
			return 3
		}
		return 4
	}
	return 9
}

// orderParts 将键串重排为平台习惯的书写顺序。作者随手写 k+shift+mod，
// 显示时得长成用户认得的样子；Caps 与 Plain 共用它，两者才不会各排各的。
func orderParts(parts []string, apple bool) []string {
	out := append([]string(nil), parts...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && partRank(strings.ToLower(out[j]), apple) < partRank(strings.ToLower(out[j-1]), apple); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
