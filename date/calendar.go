package date

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// CalendarState 管理日历显示的月份（View）与键盘游标（Cursor），
// 以及范围选择进行中的临时态。由调用方持有，跨帧保存，不保存 Element。
type CalendarState struct {
	view   time.Time
	cursor time.Time
	// 范围选择：pending=true 表示已点起点、等待终点；hover 记录悬停预览终点。
	pending  bool
	hover    time.Time
	hasHover bool
}

// NewCalendarState 以 anchor 所在月初始化视图与游标。
func NewCalendarState(anchor time.Time) *CalendarState {
	return &CalendarState{view: monthStart(anchor), cursor: startOfDay(anchor)}
}

// View 返回当前显示月份。
func (s *CalendarState) View() time.Time { return s.view }

// SetView 设置显示月份（会归一到月初）。
func (s *CalendarState) SetView(t time.Time) { s.view = monthStart(t) }

// Cursor 返回键盘游标日期。
func (s *CalendarState) Cursor() time.Time { return s.cursor }

// Options 配置日历外观与边界。
type Options struct {
	// Locale 决定星期/月份名与一周起始日；nil 时用英文。
	Locale *Locale
	// Min/Max 是可选的可选日期边界，游标与点击都会被钳制。
	Min, Max *time.Time
	// Disabled 禁止交互。
	Disabled bool
	// ShowOutside 是否显示上下月补位日（灰显、可点）。
	ShowOutside bool
	// Today 标记“今天”的样式；nil 时用 time.Now()。
	Today *time.Time
	// AriaLabel 是网格的无障碍名；空时用 "Calendar"。
	AriaLabel string
	// OnSelect 在选定一个日期（或范围端点变化）后调用。
	OnSelect func()
}

// Calendar 渲染单日期选择日历：月/年标题 + 翻页 + 星期表头 + 6×7 日期网格，
// 支持鼠标点击与键盘方向键/PageUp/PageDown/Home/End 导航、Enter 选定。
//
// selected 指向调用方的选中值；st 为视图/游标状态（nil 时按 selected 自动初始化）。
// 调用前需 c.Key 给予稳定身份。
func Calendar(c *ui.Context, o Options, selected *time.Time, st *CalendarState) ui.Element {
	if selected == nil {
		panic("date.Calendar: selected must not be nil")
	}
	if st == nil {
		st = NewCalendarState(*selected)
	}
	return renderCalendar(c, o, st, func(day time.Time, outside bool) (bool, bool, func()) {
		return sameDay(day, *selected), false, func() { *selected = day }
	}, func() *time.Time { return selected }, nil, nil)
}

// renderCalendar 是单日期与范围日历共用的绘制体：头部、星期行、日期网格与键盘处理。
// styleDay 返回 (选中, 在范围内) 供着色，并返回点击时写回模型的闭包；
// endpoint 返回当前主选中（供游标初始化）；range 非空时启用范围悬停预览。
func renderCalendar(
	c *ui.Context, o Options, st *CalendarState,
	styleDay func(day time.Time, outside bool) (selected, inRange bool, onPick func()),
	endpoint func() *time.Time,
	isInRange func(day time.Time) bool,
	isEndpoint func(day time.Time) bool,
) ui.Element {
	loc := orLocale(o.Locale)
	pal := theme.Palette(c)
	if st.view.IsZero() {
		base := time.Now()
		if ep := endpoint(); ep != nil && !ep.IsZero() {
			base = *ep
		}
		st.view = monthStart(base)
		st.cursor = startOfDay(base)
	}
	today := time.Now()
	if o.Today != nil {
		today = *o.Today
	}

	root := ui.Column(c).Gap(theme.Space(c, 1)).Shrink(0).MinWidth(280).
		Focusable().Role(ui.RoleGrid).
		Label(orDefault(o.AriaLabel, "Calendar"))

	// 键盘导航：容器持有焦点，方向键移动游标，Enter/Space 选定游标日期。
	registerKeys(c, root, st, o, func(day time.Time) {
		if _, _, pick := styleDay(day, false); pick != nil {
			pick()
			if o.OnSelect != nil {
				o.OnSelect()
			}
		}
		st.view = ensureMonth(st.view, st.cursor)
	})

	root.Children(func() {
		renderHeader(c, pal, st, o, loc)
		renderWeekdayRow(c, pal, loc)
		days := gridDays(st.view, loc.FirstDay)
		ui.Column(c).Gap(0).Children(func() {
			for w := 0; w < 6; w++ {
				ui.Row(c).Children(func() {
					for d := 0; d < 7; d++ {
						day := days[w*7+d]
						outside := day.Month() != st.view.Month()
						renderDay(c, pal, st, o, day, outside, today, styleDay, isInRange, isEndpoint)
					}
				})
			}
		})
	})
	return root
}

// registerKeys 在容器上登记日历键盘操作。
func registerKeys(c *ui.Context, root ui.Element, st *CalendarState, o Options, choose func(time.Time)) {
	move := func(deltaDays int) {
		st.cursor = clampDay(st.cursor.AddDate(0, 0, deltaDays), o.Min, o.Max)
		st.view = ensureMonth(st.view, st.cursor)
	}
	shiftMonth := func(n int) {
		st.cursor = clampDay(addMonths(st.cursor, n), o.Min, o.Max)
		st.view = monthStart(st.cursor)
	}
	if !o.Disabled {
		if root.OverlayShortcut(0, ui.KeyLeft) {
			move(-1)
		}
		if root.OverlayShortcut(0, ui.KeyRight) {
			move(1)
		}
		if root.OverlayShortcut(0, ui.KeyUp) {
			move(-7)
		}
		if root.OverlayShortcut(0, ui.KeyDown) {
			move(7)
		}
		if root.OverlayShortcut(ui.Shift, ui.KeyPageUp) {
			shiftMonth(-12)
		}
		if root.OverlayShortcut(ui.Shift, ui.KeyPageDown) {
			shiftMonth(12)
		}
		if root.OverlayShortcut(0, ui.KeyPageUp) {
			shiftMonth(-1)
		}
		if root.OverlayShortcut(0, ui.KeyPageDown) {
			shiftMonth(1)
		}
		if root.OverlayShortcut(0, ui.KeyHome) {
			// 跳到本周第一天。
			st.cursor = startOfWeek(st.cursor, orLocale(o.Locale).FirstDay)
			st.view = ensureMonth(st.view, st.cursor)
		}
		if root.OverlayShortcut(0, ui.KeyEnd) {
			st.cursor = endOfWeek(st.cursor, orLocale(o.Locale).FirstDay)
			st.view = ensureMonth(st.view, st.cursor)
		}
		if root.OverlayShortcut(0, ui.KeyEnter) || root.OverlayShortcut(0, ui.KeySpace) {
			choose(st.cursor)
		}
	}
}

// renderHeader 画月份/年份标题与上下一月、上下一年翻页按钮。
func renderHeader(c *ui.Context, pal theme.Colors, st *CalendarState, o Options, loc *Locale) {
	cell := func(label string, icon *ui.SVG, fn func()) {
		b := ui.ButtonBase(c.Key(label)).Label(label).Tooltip(label).
			Size(theme.Space(c, 6), theme.Space(c, 6)).Padding(0).Shrink(0).
			Radius(theme.Radius(c, theme.RadiusMd)).TextColor(pal.MutedForeground).
			Cursor(ui.CursorPointer).AlignItems(ui.Center).Justify(ui.Center).Disabled(o.Disabled)
		if b.Hovered() {
			b.Background(pal.Secondary).TextColor(pal.Foreground)
		}
		b.Children(func() { ui.Icon(c, icon).Size(theme.Space(c, 4), theme.Space(c, 4)) })
		if b.Clicked() && !o.Disabled {
			fn()
		}
	}
	ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Padding(0, theme.Space(c, 1)).Children(func() {
		cell("Previous year", lucide.ChevronsLeft(), func() {
			st.cursor = clampDay(addMonths(st.cursor, -12), o.Min, o.Max)
			st.view = monthStart(st.view).AddDate(-1, 0, 1)
		})
		cell("Previous month", lucide.ChevronLeft(), func() {
			st.cursor = clampDay(addMonths(st.cursor, -1), o.Min, o.Max)
			st.view = prevMonth(st.view)
		})
		ui.Text(c, loc.monthName(st.view.Month())+" "+itoa(st.view.Year())).
			FontWeight(600).FontSize(theme.FontSize(c, 1)).Grow(1).Center().SingleLine()
		cell("Next month", lucide.ChevronRight(), func() {
			st.cursor = clampDay(addMonths(st.cursor, 1), o.Min, o.Max)
			st.view = nextMonth(st.view)
		})
		cell("Next year", lucide.ChevronsRight(), func() {
			st.cursor = clampDay(addMonths(st.cursor, 12), o.Min, o.Max)
			st.view = monthStart(st.view).AddDate(1, 0, -1)
		})
	})
}

// renderWeekdayRow 画星期表头。
func renderWeekdayRow(c *ui.Context, pal theme.Colors, loc *Locale) {
	labels := loc.weekLabels()
	ui.Row(c).Children(func() {
		for _, w := range labels {
			ui.Box(c).Grow(1).MinWidth(0).Size(0, theme.Space(c, 5)).
				AlignItems(ui.Center).Justify(ui.Center).
				Children(func() {
					ui.Text(c, w).FontSize(theme.FontSize(c, 0.75)).
						TextColor(pal.MutedForeground)
				})
		}
	})
}

// renderDay 画一个日期单元格：非聚焦、可点击的 Box，保证键盘焦点留在容器。
func renderDay(
	c *ui.Context, pal theme.Colors, st *CalendarState, o Options,
	day time.Time, outside bool, today time.Time,
	styleDay func(time.Time, bool) (bool, bool, func()),
	isInRange func(time.Time) bool,
	isEndpoint func(time.Time) bool,
) {
	selected, inRange, _ := styleDay(day, outside)
	cell := ui.Box(c).Grow(1).MinWidth(0).Size(0, theme.Space(c, 7)).
		AlignItems(ui.Center).Justify(ui.Center).
		Radius(theme.Radius(c, theme.RadiusMd)).
		Label(day.Format("2006-01-02")).Tooltip(day.Format("2006-01-02"))
	if isInRange != nil {
		inRange = isInRange(day)
	}
	endpoint := isEndpoint != nil && isEndpoint(day)
	// 范围中段用浅底，两端用实底强调色，不只靠颜色：端点加粗。
	switch {
	case selected || endpoint:
		cell.Background(pal.Accent).TextColor(pal.AccentFg)
	case inRange:
		cell.Background(pal.Accent.Alpha(0.15)).TextColor(pal.Foreground)
	default:
		cell.TextColor(dayColor(pal, outside, o, day))
		if !outside && !o.Disabled && cell.Hovered() {
			cell.Background(pal.Secondary)
		}
	}
	if sameDay(day, today) && !selected {
		cell.Border(1, pal.Accent)
	}
	if sameDay(day, st.cursor) {
		cell.Border(1, pal.Ring)
	}
	disabled := !withinBounds(day, o.Min, o.Max) || outside && !o.ShowOutside || o.Disabled
	cell.Children(func() {
		ui.Text(c, itoa(day.Day())).FontSize(theme.FontSize(c, 0.9)).
			FontWeight(dayWeight(selected || endpoint, sameDay(day, today))).SingleLine()
	})
	if !disabled && cell.Clicked() {
		st.cursor = day
		st.view = ensureMonth(st.view, day)
		if _, _, pick := styleDay(day, outside); pick != nil {
			pick()
		}
		if o.OnSelect != nil {
			o.OnSelect()
		}
	}
	if !disabled && cell.Hovered() {
		st.hover, st.hasHover = day, true
	}
}

// dayColor 决定日期文字颜色：补位日、禁用日更淡。
func dayColor(pal theme.Colors, outside bool, o Options, day time.Time) ui.Color {
	if outside {
		return pal.MutedForeground.Alpha(0.6)
	}
	if !withinBounds(day, o.Min, o.Max) {
		return pal.MutedForeground.Alpha(0.5)
	}
	return pal.Foreground
}

// dayWeight 让选中/今天用更粗字重，配合颜色双重表达状态。
func dayWeight(selected, isToday bool) int {
	if selected || isToday {
		return 600
	}
	return 400
}

// --- 纯日期算术 ---

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func nextMonth(t time.Time) time.Time { return monthStart(t).AddDate(0, 1, 0) }
func prevMonth(t time.Time) time.Time { return monthStart(t).AddDate(0, -1, 1) }

// addMonths 增加 n 个月，把溢出当月天数的日子钳到该月最后一天（避免 1/31 +1 变 3/3）。
func addMonths(t time.Time, n int) time.Time {
	day := t.Day()
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	target := first.AddDate(0, n, 0)
	last := daysInMonth(target.Year(), target.Month())
	if day > last {
		day = last
	}
	return time.Date(target.Year(), target.Month(), day, 0, 0, 0, 0, t.Location())
}

func daysInMonth(year int, m time.Month) int {
	return time.Date(year, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// gridDays 返回覆盖 view 月份的 42 个（6 周）日期，从 firstDay 对齐。
func gridDays(view time.Time, firstDay time.Weekday) []time.Time {
	first := monthStart(view)
	offset := (int(first.Weekday()) - int(firstDay) + 7) % 7
	start := first.AddDate(0, 0, -offset)
	days := make([]time.Time, 42)
	for i := range days {
		days[i] = start.AddDate(0, 0, i)
	}
	return days
}

// ensureMonth 若 cursor 不在 view 月内，则把视图切到 cursor 所在月。
func ensureMonth(view, cursor time.Time) time.Time {
	if view.Year() == cursor.Year() && view.Month() == cursor.Month() {
		return view
	}
	return monthStart(cursor)
}

// clampDay 把 day 钳到 [min, max]（任一侧可为 nil）。
func clampDay(day time.Time, min, max *time.Time) time.Time {
	if min != nil && day.Before(startOfDay(*min)) {
		return startOfDay(*min)
	}
	if max != nil && day.After(startOfDay(*max)) {
		return startOfDay(*max)
	}
	return day
}

// withinBounds 判断 day 是否在 [min, max] 内。
func withinBounds(day time.Time, min, max *time.Time) bool {
	d := startOfDay(day)
	if min != nil && d.Before(startOfDay(*min)) {
		return false
	}
	if max != nil && d.After(startOfDay(*max)) {
		return false
	}
	return true
}

// startOfWeek 返回 day 所在周（按 firstDay 起始）的第一天。
func startOfWeek(day time.Time, firstDay time.Weekday) time.Time {
	diff := (int(day.Weekday()) - int(firstDay) + 7) % 7
	return day.AddDate(0, 0, -diff)
}

// endOfWeek 返回 day 所在周的最后一天。
func endOfWeek(day time.Time, firstDay time.Weekday) time.Time {
	return startOfWeek(day, firstDay).AddDate(0, 0, 6)
}

func orDefault(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
