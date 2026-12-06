package components

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// HotkeyInputWords 注入 HotkeyInput 的界面文案，避免库内置翻译目录。
// 所有字段必须非空，否则组件使用对应的英文 fallback。
type HotkeyInputWords struct {
	// Placeholder 是没有快捷键时显示的文字（如"按下按键录制快捷键"）。
	Placeholder string
	// Reset 是恢复默认按钮的无障碍名称（如"恢复默认"）。
	Reset string
	// Clear 是清空按钮的无障碍名称（如"清空快捷键"）。
	Clear string
	// ConflictTip 是快捷键冲突时的提示文字（如"与其他快捷键冲突"）。
	ConflictTip string
	// InvalidTip 是无效输入时的提示文字（如"需要修饰键与普通键组合"）。
	InvalidTip string
}

// HotkeyInputOptions 配置 HotkeyInput 的行为，零值使用合理默认。
type HotkeyInputOptions struct {
	// Words 注入界面文案；nil 时使用内置英文 fallback。
	Words *HotkeyInputWords
	// Placeholder 是没有快捷键时的占位文字；Words 非 nil 时由 Words.Placeholder 覆盖。
	Placeholder string
	// ResetValue 是"恢复默认"目标值；空字符串隐藏恢复按钮。
	ResetValue string
	// AllowClear 在值非空时显示清空按钮。
	AllowClear bool
	// Conflicts 是已占用的快捷键列表，录制时命中这些值触发 OnConflict 而不写入 value。
	Conflicts []string
	// OnConflict 在快捷键冲突时调用，传入被拒绝的键串。
	OnConflict func(keys string)
	// Platform 控制键名风格和 mod 映射。
	Platform HotkeyPlatform
	// Disabled 禁用录制，不允许改变 value。
	Disabled bool
}

// hotkeyRecord 跟踪当前录制会话的状态，通过 ui.Local 保存，不跨帧泄漏 Element。
type hotkeyRecord struct {
	invalid  bool
	conflict bool
}

// hotkeyFallbackWords 提供 Words=nil 时的英文默认文案。
var hotkeyFallbackWords = HotkeyInputWords{
	Placeholder: "Press keys to record",
	Reset:       "Reset shortcut",
	Clear:       "Clear shortcut",
	ConflictTip: "Shortcut conflicts with another binding",
	InvalidTip:  "Requires a modifier key plus one other key",
}

// HotkeyInput 录制键盘快捷键并写入 *value，格式与 Hotkey 一致（如 "mod+shift+k"）。
//
// 交互：
//   - 点击控件开始录制（获得焦点后直接按键）；
//   - Esc 取消当前按键，不改变 value；
//   - Tab（无修饰）正常失焦，不写入 value；
//   - 单独按下修饰键（无其他键）不写入，并触发 invalid 状态；
//   - 与 p.Conflicts 中某项相同时触发 OnConflict，不写入；
//   - 失焦、禁用时取消录制状态。
//
// 返回的是可聚焦的 control（ui.ButtonBase），宿主可继续链式配置。
// 调用前使用 c.Key("hotkey-input") 给予稳定身份。
func HotkeyInput(c *ui.Context, value *string, p HotkeyInputOptions) ui.Element {
	if value == nil {
		panic("components.HotkeyInput: value must not be nil")
	}
	t := c.Theme()
	w := hotkeyFallbackWords
	if p.Words != nil {
		w = *p.Words
	}
	if p.Placeholder != "" {
		w.Placeholder = p.Placeholder
	}

	col := ui.Column(c).Gap(4).FillWidth()
	var control ui.Element
	col.Children(func() {
		box := ui.Row(c).
			MinHeight(32).
			PaddingX(10).
			Gap(8).
			Radius(t.Radius).
			AlignItems(ui.Center).
			FontSize(14).
			TextColor(t.Text)
		rec := ui.Local(box, "record", func() hotkeyRecord { return hotkeyRecord{} })
		box.Border(1, t.Border)
		box.Children(func() {
			control = ui.ButtonBase(c).
				Role(ui.RoleTextField).
				Grow(1).MinWidth(0).
				AlignSelf(ui.Stretch).
				AlignItems(ui.Center).
				Justify(ui.Start).
				Cursor(ui.CursorText).
				FocusRing(false)
			if p.Disabled {
				control.Disabled(true).Cursor(ui.CursorNotAllowed)
				box.Opacity(0.5)
			}
			control.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind != ui.InputKeyDown || p.Disabled {
					return false
				}
				// Tab 无修饰键时正常失焦，不拦截。
				if ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
					return false
				}
				// Esc 取消当前录制，不写入。
				if ev.Key == ui.KeyEscape && ev.Mods == 0 {
					rec.invalid, rec.conflict = false, false
					sound.Play(sound.Close)
					return true
				}
				keys, ok := FormatHotkey(ev.Mods, ev.Key, p.Platform)
				if !ok {
					return true
				}
				mods, _, _ := HotkeyBinding(keys, p.Platform)
				rec.invalid, rec.conflict = mods == 0, false
				switch {
				case rec.invalid:
					// 单独修饰键，不写入，显示提示。
					// 组合还没录完，此时不出声。
				case slices.Contains(p.Conflicts, keys) && keys != p.ResetValue:
					rec.conflict = true
					sound.Play(sound.Error)
					if p.OnConflict != nil {
						p.OnConflict(keys)
					}
				default:
					*value = keys
					rec.invalid, rec.conflict = false, false
					sound.Play(sound.Select)
				}
				return true
			})
			focused := control.Focused()
			if focused {
				box.Background(t.Surface).Border(1, t.Accent)
			}
			control.Children(func() {
				if *value == "" {
					ui.Text(c, w.Placeholder).TextColor(t.TextMuted).SingleLine()
					return
				}
				Hotkey(c, *value, HotkeyOptions{Platform: p.Platform})
			})
			// 非聚焦且有值且未禁用时，在右侧显示操作按钮。
			if focused || *value == "" || p.Disabled {
				return
			}
			ui.Row(c).Gap(2).MarginEnd(-4).Shrink(0).AlignItems(ui.Center).Children(func() {
				if p.ResetValue != "" && *value != p.ResetValue {
					// 恢复默认按钮：小图标文字按钮，使用 ButtonBase 保持键盘可访问性。
					btn := kit.Press(ui.ButtonBase(c.Key("reset")).
						Label(w.Reset).Tooltip(w.Reset).
						Padding(2, 6).Radius(max(2, t.Radius-2)).
						FontSize(12).TextColor(t.TextMuted).Cursor(ui.CursorPointer))
					if btn.Hovered() {
						btn.Background(t.Text.Alpha(0.07))
					}
					btn.Children(func() { ui.Icon(c, lucide.RotateCcw()).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx) })
					if kit.Clicked(btn, sound.Select) {
						*value = p.ResetValue
						rec.invalid, rec.conflict = false, false
					}
				}
				if p.AllowClear {
					btn := kit.Press(ui.ButtonBase(c.Key("clear")).
						Label(w.Clear).Tooltip(w.Clear).
						Padding(2, 6).Radius(max(2, t.Radius-2)).
						FontSize(12).TextColor(t.TextMuted).Cursor(ui.CursorPointer))
					if btn.Hovered() {
						btn.Background(t.Text.Alpha(0.07))
					}
					btn.Children(func() { ui.Icon(c, lucide.X()).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx) })
					// 清空走 Close，与 search_field 的清除键同一个说法。
					if kit.Clicked(btn, sound.Close) {
						*value = ""
						rec.invalid, rec.conflict = false, false
					}
				}
			})
		})
		// 错误提示文字在 box 下方，不影响控件高度。
		switch {
		case rec.conflict:
			ui.Text(c, w.ConflictTip).FontSize(12).TextColor(t.Danger)
		case rec.invalid:
			ui.Text(c, w.InvalidTip).FontSize(12).TextColor(t.Danger)
		}
	})
	return control
}
