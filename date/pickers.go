package date

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// PickerOptions 配置 DatePicker / DateRangePicker。
type PickerOptions struct {
	// Label 是触发按钮的无障碍名。
	Label string
	// Placeholder 未选择时的提示文字。
	Placeholder string
	// Locale 传给内嵌日历。
	Locale *Locale
	// Min/Max 传给内嵌日历。
	Min, Max *time.Time
	// Disabled 禁止打开。
	Disabled bool
	// Width 固定宽度；0 表示 Grow(1)。
	Width float32
	// Clearable 允许清空选择（显示 × 按钮）。
	Clearable bool
	// Today 传给内嵌日历的“今天”。
	Today *time.Time
	// OnSelect 在选择变化后调用。
	OnSelect func()
}

// DatePicker 是一个触发按钮 + 浮层日历：点击按钮弹出 Calendar，选定日期后关闭并回写 *date。
//
// st 保存日历视图/游标（nil 时按 date 初始化）。调用前需 c.Key 给予稳定身份。
func DatePicker(c *ui.Context, date *time.Time, st *CalendarState, o PickerOptions) ui.Element {
	if date == nil {
		panic("date.DatePicker: date must not be nil")
	}
	if st == nil {
		st = NewCalendarState(defaultTime(*date))
	}
	pal := theme.Palette(c)
	label := orDefault(o.Label, "Pick a date")
	// 本实例的根容器：消费调用方的 c.Key，使内部固定键按实例隔离，
	// 避免同一父下多个 picker 的触发按钮键冲突。
	root := ui.Row(c)
	var trigger ui.Element
	root.Children(func() {
		holder := ui.Box(c).Absolute().Size(0, 0) // 状态载体，跨帧保存 open
		open := ui.Local(holder, "picker-open", func() bool { return false })
		trigger = pickerTrigger(c, pal, o.Width, label, formatDateOr(*date, o.Placeholder), *open, o.Disabled, func() {
			*open = !*open
		})
		ui.Popover(c, trigger, open, func() {
			panel := ui.Column(c).Gap(theme.Space(c, 1)).Padding(theme.Space(c, 2)).
				Background(pal.Popover).Border(1, pal.Border).
				Radius(theme.Radius(c, theme.RadiusLg))
			panel.Children(func() {
				Calendar(c.Key("date-picker-cal"), Options{
					Locale: o.Locale, Min: o.Min, Max: o.Max, Today: o.Today,
					ShowOutside: true, AriaLabel: label,
					OnSelect: func() {
						*open = false
						if o.OnSelect != nil {
							o.OnSelect()
						}
					},
				}, date, st)
			})
		})
	})
	return root
}

// DateRangePicker 是触发按钮 + 浮层范围日历，回写 *pair（[0]=起，[1]=止）。
//
// 完成一段选择（点了两个端点）后自动关闭浮层。调用前需 c.Key。
func DateRangePicker(c *ui.Context, pair *[2]time.Time, st *CalendarState, o PickerOptions) ui.Element {
	if pair == nil {
		panic("date.DateRangePicker: pair must not be nil")
	}
	if st == nil {
		st = NewCalendarState(defaultTime(pair[0]))
	}
	pal := theme.Palette(c)
	label := orDefault(o.Label, "Pick a date range")
	root := ui.Row(c)
	var trigger ui.Element
	root.Children(func() {
		holder := ui.Box(c).Absolute().Size(0, 0) // 状态载体，跨帧保存 open
		open := ui.Local(holder, "rangepicker-open", func() bool { return false })
		trigger = pickerTrigger(c, pal, o.Width, label, formatRange(*pair, o.Placeholder), *open, o.Disabled, func() {
			*open = !*open
		})
		ui.Popover(c, trigger, open, func() {
			panel := ui.Column(c).Gap(theme.Space(c, 1)).Padding(theme.Space(c, 2)).
				Background(pal.Popover).Border(1, pal.Border).
				Radius(theme.Radius(c, theme.RadiusLg))
			panel.Children(func() {
				RangeCalendar(c.Key("range-cal"), Options{
					Locale: o.Locale, Min: o.Min, Max: o.Max, Today: o.Today,
					ShowOutside: true, AriaLabel: label,
					OnSelect: func() {
						// 起点+终点齐全（pending=false）才关闭，选择过程中保持展开。
						if !st.pending && o.OnSelect != nil {
							o.OnSelect()
						}
					},
				}, &pair[0], &pair[1], st)
			})
		})
	})
	return root
}

// pickerTrigger 画日期选择的触发按钮：日历图标 + 文本 + 可选清除 + 下拉箭头。
func pickerTrigger(
	c *ui.Context, pal theme.Colors, width float32, label, text string,
	open, disabled bool, onToggle func(),
) ui.Element {
	btn := ui.ButtonBase(c.Key("picker-trigger")).
		Label(label).Tooltip(label).Shrink(0).
		MinHeight(32).AlignItems(ui.Center).Gap(theme.Space(c, 2)).
		Padding(theme.Space(c, 1.5), theme.Space(c, 2)).
		Radius(theme.Radius(c, theme.RadiusMd)).
		Background(pal.Card).TextColor(pal.Foreground).
		Cursor(ui.CursorPointer).Disabled(disabled)
	if width > 0 {
		btn.Width(width)
	} else {
		btn.Grow(1).MinWidth(0)
	}
	if open {
		btn.Border(1, pal.Accent)
	} else {
		btn.Border(1, pal.Border)
		if !disabled && btn.Hovered() {
			btn.Background(pal.Secondary)
		}
	}
	btn.Children(func() {
		ui.Icon(c, lucide.Calendar()).Size(theme.Space(c, 4), theme.Space(c, 4)).
			Shrink(0).TextColor(pal.MutedForeground)
		ui.Text(c, text).SingleLine().Grow(1).Basis(0)
	})
	if btn.Clicked() {
		onToggle()
	}
	return btn
}

// defaultTime 在 t 为零值时返回 time.Now()。
func defaultTime(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now()
	}
	return t
}

// formatDateOr 显示日期或在零值时显示占位文字。
func formatDateOr(t time.Time, placeholder string) string {
	if t.IsZero() {
		return placeholder
	}
	return FormatDate(t)
}

// formatRange 显示 "起 – 止"，缺一端时用占位符。
func formatRange(pair [2]time.Time, placeholder string) string {
	if pair[0].IsZero() {
		return placeholder
	}
	if pair[1].IsZero() {
		return FormatDate(pair[0]) + " –"
	}
	return FormatDate(pair[0]) + " – " + FormatDate(pair[1])
}
