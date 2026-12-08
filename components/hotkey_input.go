package components

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
// 调用前使用 .Key("hotkey-input") 给予稳定身份（元素上，不再是 c.Key）。
//
// 1.0 之后视图只跑一次：值、invalid、conflict 都住在信号里，脸上的三处（键帽、
// 右侧按钮、错误提示）各自绑一条，点击与按键只改信号，不再靠下一次构建。
// 代价是本件只认自己的写入：宿主在外面直接改 *value 不会重画，要那种用法就把
// 它放进 ui.Dynamic，值一变重建一个。
func HotkeyInput(value *string, p HotkeyInputOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("components.HotkeyInput: value must not be nil")
	}
	t := ui.Untrack(c.Theme)
	w := hotkeyFallbackWords
	if p.Words != nil {
		w = *p.Words
	}
	if p.Placeholder != "" {
		w.Placeholder = p.Placeholder
	}

	val := ui.NewSignal(*value)
	invalid := ui.NewSignal(false)
	conflict := ui.NewSignal(false)
	// setValue 同时写指针与信号：指针是宿主的账号，信号是本件的脸。
	setValue := func(v string) {
		*value = v
		val.Set(v)
	}
	clearProblem := func() {
		invalid.Set(false)
		conflict.Set(false)
	}

	col := ui.Column().Style(s.Gap(4), s.Width(s.Fill))
	var control ui.Element
	col.Children(func() {
		box := ui.Row().Style(s.MinHeight(32), s.Padding(0, 10, 0, 10), s.Gap(8), s.Radius(t.Radius),
			s.Align(s.Center), s.FontSize(14), s.TextColor(s.Palette.Text),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			// 聚焦是引擎在绘制期解析的状态：框自己亮边，不必为此留一份只读的状态。
			s.FocusWithin(s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Accent)))
		if p.Disabled {
			// 禁用只是变淡，录制与按钮都已经各自关掉，这里不再拦一次。
			box.Style(s.Opacity(0.5))
		}
		box.Children(func() {
			control = ui.ButtonBase().
				Role(ui.RoleTextField).
				Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorText)).
				FocusRing(false)
			if p.Disabled {
				control.Style(s.Cursor(s.CursorNotAllowed))
			}
			control.OnKey(func(ev ui.KeyEvent) bool {
				if p.Disabled {
					return false
				}
				// Tab 无修饰键时正常失焦，不拦截。
				if ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
					return false
				}
				// Esc 取消当前录制，不写入。
				if ev.Key == ui.KeyEscape && ev.Mods == 0 {
					clearProblem()
					sound.Play(sound.Close)
					return true
				}
				keys, ok := FormatHotkey(ev.Mods, ev.Key, p.Platform)
				if !ok {
					return true
				}
				mods, _, _ := HotkeyBinding(keys, p.Platform)
				// 单独修饰键：组合还没录完，不写入、不出声，只把提示挂出来。
				if mods == 0 {
					invalid.Set(true)
					conflict.Set(false)
					return true
				}
				switch {
				case slices.Contains(p.Conflicts, keys) && keys != p.ResetValue:
					conflict.Set(true)
					invalid.Set(false)
					sound.Play(sound.Error)
					if p.OnConflict != nil {
						p.OnConflict(keys)
					}
				default:
					setValue(keys)
					clearProblem()
					sound.Play(sound.Select)
				}
				return true
			})
			control.Children(func() {
				// 键帽按值换：读 val 的 Dynamic 在值一变时就地重建这一行，
				// 空值则退回占位文字，不必再写两遍 if。
				ui.Dynamic(func() {
					if val.Get() == "" {
						ui.Text(w.Placeholder).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						return
					}
					Hotkey(val.Get(), HotkeyOptions{Platform: p.Platform})
				})
			})
			// 非聚焦且有值且未禁用时，在右侧显示操作按钮。Focused 在绑定里是
			// 可跟随的读，Show 因此会在聚焦进出时自己换分支。
			ui.Show(func() bool {
				return !control.Focused() && val.Get() != "" && !p.Disabled
			}, func() {
				ui.Row().Style(s.Gap(2), s.MarginEnd(-4), s.NoShrink(true), s.Align(s.Center)).Children(func() {
					if p.ResetValue != "" {
						ui.Show(func() bool { return val.Get() != p.ResetValue }, func() {
							iconButton(w.Reset, "reset", lucide.RotateCcw(), t.Radius, func() {
								setValue(p.ResetValue)
								clearProblem()
							}, sound.Select)
						})
					}
					if p.AllowClear {
						iconButton(w.Clear, "clear", lucide.X(), t.Radius, func() {
							setValue("")
							clearProblem()
						}, sound.Close)
					}
				})
			})
		})
		// 错误提示文字在 box 下方，不影响控件高度；冲突优先于无效。
		ui.Show(func() bool { return conflict.Get() }, func() {
			ui.Text(w.ConflictTip).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})
		ui.Show(func() bool { return !conflict.Get() && invalid.Get() }, func() {
			ui.Text(w.InvalidTip).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})
	})
	return control
}

// iconButton 是 HotkeyInput 右侧那两颗小图标按钮的画法：按住有回弹、悬停有底、
// 点完发一声。两处一模一样，收在这里免得改一处忘一处。
func iconButton(name, key string, glyph *ui.SVG, radius float32, run func(), cue sound.Cue) {
	btn := kit.Press(ui.ButtonBase().Key(key).Label(name).Tooltip(name).
		Style(s.Padding(2, 6), s.Radius(max(2, radius-2)), s.FontSize(12),
			s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
			// 悬停底色交给引擎解析，不再自己读一次 Hovered() 再补一笔。
			s.Hover(s.Background(s.Palette.Text.Alpha(0.07)))))
	btn.Children(func() {
		ui.Icon(glyph).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
	})
	kit.Click(btn, cue, run)
}
