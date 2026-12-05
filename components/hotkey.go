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
	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/egoist/mygo/ui"
)

// 快捷键的解析、格式化与键帽渲染都住在 tier-1 的 hotkey 包（单一权威实现），
// 这里只保留 components 历史公开的名字，委托到 hotkey，不复制逻辑。
//
// HotkeyInput 也复用这些门面，所以本文件必须与 hotkey_input.go 同在 components 包。

// HotkeyVariant 是 hotkey.Variant 的别名，键帽显示风格。
type HotkeyVariant = hotkey.Variant

// 键帽风格别名，指向 hotkey 的同名常量。
const (
	HotkeyFilled     = hotkey.Filled
	HotkeyOutlined   = hotkey.Outlined
	HotkeyBorderless = hotkey.Borderless
)

// HotkeyPlatform 是 hotkey.Platform 的别名，决定 mod 映射与键名风格。
type HotkeyPlatform = hotkey.Platform

// 平台风格别名，指向 hotkey 的同名常量。
const (
	HotkeyAuto  = hotkey.Auto
	HotkeyApple = hotkey.Apple
	HotkeyOther = hotkey.Other
)

// HotkeyOptions 是 hotkey.Options 的别名，配置 Hotkey 的外观。
type HotkeyOptions = hotkey.Options

// Hotkey 将以 "+" 连接的快捷键字符串（如 "mod+shift+k"）渲染成键帽行。
// mod 在 Apple 设备上显示 ⌘ 并映射为 ui.Super，其他设备显示 Ctrl 并映射为 ui.Ctrl。
//
// 返回的 ui.Row 元素只在当前构建轮有效。
func Hotkey(c *ui.Context, keys string, p HotkeyOptions) ui.Element {
	return hotkey.Caps(c, keys, p)
}

// HotkeyBinding 把 "mod+shift+k" 解析为 (ui.Modifiers, ui.Key, bool)。
// 无法识别时返回 false。platform=HotkeyAuto 时读取当前 OS。
func HotkeyBinding(keys string, platform HotkeyPlatform) (ui.Modifiers, ui.Key, bool) {
	return hotkey.Binding(keys, platform)
}

// FormatHotkey 把 (ui.Modifiers, ui.Key) 格式化为 Hotkey 接受的标准字符串（如 "mod+shift+k"）。
// 无法命名时（纯修饰符、未知键）返回 false。platform=HotkeyAuto 时读取当前 OS。
func FormatHotkey(mods ui.Modifiers, key ui.Key, platform HotkeyPlatform) (string, bool) {
	return hotkey.Format(mods, key, platform)
}
