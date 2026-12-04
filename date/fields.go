package date

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// FieldOptions 配置 DateField / TimeField 的文本输入行为。
type FieldOptions struct {
	// Label 是无障碍名。
	Label string
	// Placeholder 空时的提示文字。
	Placeholder string
	// Disabled 禁止编辑。
	Disabled bool
	// Width 固定宽度；0 表示 Grow(1)。
	Width float32
	// Locale 仅影响展示辅助；解析用固定的常见格式集，避免区域歧义。
	Locale *Locale
	// Min/Max 是可选边界（仅日期比较，时间部分忽略）。
	Min, Max *time.Time
	// OnChange 在值成功解析并更新后调用。
	OnChange func()
	// OnInvalid 在提交的内容无法解析或越界时调用。
	OnInvalid func()
}

// DateField 是一个手写日期输入框：绑定 *date，接受多种常见格式（见 ParseDate），
// 失焦/回车时解析并写回，非法或越界则触发 OnInvalid 且不改动原值。
//
// 显示缓冲通过 ui.Local 保存，未编辑时用 date 的 ISO 串回填。调用前需 c.Key。
func DateField(c *ui.Context, date *time.Time, o FieldOptions) ui.Element {
	if date == nil {
		panic("date.DateField: date must not be nil")
	}
	return textField(c, date, o, false, FormatDate, ParseDate)
}

// TimeField 是一个手写时间输入框（HH:MM，24 小时制），绑定 *tm 的时分，
// 保留原有的日期/时区部分。解析失败触发 OnInvalid。调用前需 c.Key。
func TimeField(c *ui.Context, tm *time.Time, o FieldOptions) ui.Element {
	if tm == nil {
		panic("date.TimeField: tm must not be nil")
	}
	return textField(c, tm, o, true, FormatTime, ParseTime)
}

// textField 是 DateField/TimeField 的共用实现，用格式化/解析函数参数化。
// timeOnly=true 时提交只替换时分、保留日期；否则整体替换日期。
func textField(
	c *ui.Context, t *time.Time, o FieldOptions, timeOnly bool,
	format func(time.Time) string,
	parse func(string) (time.Time, bool),
) ui.Element {
	pal := theme.Palette(c)
	label := orDefault(o.Label, "Date")
	if timeOnly {
		label = orDefault(o.Label, "Time")
	}
	row := ui.Row(c).AlignItems(ui.Center).MinHeight(32).Shrink(0).
		Radius(theme.Radius(c, theme.RadiusMd)).Border(1, pal.Border).Background(pal.Card).
		Label(label).Tooltip(label)
	if o.Width > 0 {
		row.Width(o.Width)
	} else {
		row.Grow(1).MinWidth(0)
	}
	// buf 与 focused 绑定到 row（在构建树内），跨帧保持。
	buf := ui.Local(row, "field-buf", func() string {
		if t.IsZero() {
			return ""
		}
		return format(*t)
	})
	lastModel := ui.Local(row, "field-model", func() string { return format(*t) })
	focused := ui.Local(row, "field-focused", func() bool { return false })
	// 外部（如日历）改了值且未聚焦时，同步显示缓冲。
	if cur := format(*t); cur != *lastModel {
		*lastModel = cur
		if !*focused {
			*buf = cur
		}
	}
	placeholder := o.Placeholder
	if placeholder == "" {
		if timeOnly {
			placeholder = "HH:MM"
		} else {
			placeholder = "YYYY-MM-DD"
		}
	}
	row.Children(func() {
		input := ui.TextInput(c, buf).Label(label).Tooltip(label).
			Placeholder(placeholder).Grow(1).MinWidth(0).Padding(6, 8).
			Border(0, ui.Color{}).Background(ui.Color{}).MaxLength(32)
		if o.Disabled {
			input.Disabled(true)
		}
		if input.Focused() {
			row.Border(1, pal.Accent)
		}
		wasFocused := *focused
		*focused = input.Focused()
		commit := func() {
			v := strings.TrimSpace(*buf)
			if v == "" {
				if o.OnInvalid != nil {
					o.OnInvalid()
				}
				return
			}
			parsed, ok := parse(v)
			if !ok || !fieldWithin(parsed, o.Min, o.Max) {
				if o.OnInvalid != nil {
					o.OnInvalid()
				}
				if !t.IsZero() {
					*buf = format(*t)
				}
				return
			}
			mergeInto(t, parsed, timeOnly)
			*buf = format(*t)
			*lastModel = format(*t)
			if o.OnChange != nil {
				o.OnChange()
			}
		}
		if input.Submitted() {
			commit()
		} else if wasFocused && !input.Focused() {
			// 刚失焦：尝试提交，允许用户点别处完成输入。
			commit()
		}
	})
	return row
}

// fieldWithin 判断解析结果是否在 [min,max]（按日期比较）。
func fieldWithin(v time.Time, min, max *time.Time) bool {
	return withinBounds(v, min, max)
}

// mergeInto 把解析结果写入目标：时间字段只替换时分、保留日期与时区，
// 日期字段整体替换（时分清零）。
func mergeInto(dst *time.Time, v time.Time, timeOnly bool) {
	if timeOnly {
		*dst = time.Date(dst.Year(), dst.Month(), dst.Day(), v.Hour(), v.Minute(), 0, 0, dst.Location())
		return
	}
	*dst = v
}

// --- 纯格式化 / 解析 ---

// dateLayouts 是 ParseDate 依次尝试的格式。含 ISO、常见斜杠/点分隔与无分隔。
var dateLayouts = []string{
	"2006-01-02", "2006/01/02", "2006.01.02",
	"01/02/2006", "1/2/2006", "02-01-2006",
	"20060102", "2006-1-2", "01/02/06",
}

// FormatDate 以 ISO 格式（2006-01-02）显示日期；零值返回空串。
func FormatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

// FormatTime 以 24 小时制 HH:MM 显示时间；零值返回空串。
func FormatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("15:04")
}

// ParseDate 依次尝试 dateLayouts 解析字符串为纯日期（时分清零）。
// 纯函数，供单测。全部失败返回 (zero,false)。
func ParseDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range dateLayouts {
		if v, err := time.Parse(layout, s); err == nil {
			return time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.Local), true
		}
	}
	return time.Time{}, false
}

// ParseTime 解析 HH:MM（允许 H:MM 与前后空白）。返回只有时分的零日期时间。
// 纯函数，供单测。
func ParseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	v, err := time.Parse("15:04", s)
	if err != nil {
		// 尝试补前导零，如 "9:05"。
		if v, err = time.Parse("3:04", s); err != nil {
			return time.Time{}, false
		}
	}
	return time.Date(0, 1, 1, v.Hour(), v.Minute(), 0, 0, time.Local), true
}
