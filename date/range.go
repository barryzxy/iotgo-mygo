package date

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// RangeCalendar 渲染范围日期选择日历：第一次点击定起点，移动鼠标实时预览，
// 第二次点击定终点（自动排序）；再次点击重新起一段。键盘 Enter 选定当前游标。
//
// start/end 指向调用方的两个端点；未完成选择时 end 保持原值（nil-safe 由调用方保证非空指针）。
// 调用前需 c.Key 给予稳定身份。
func RangeCalendar(c *ui.Context, o Options, start, end *time.Time, st *CalendarState) ui.Element {
	if start == nil || end == nil {
		panic("date.RangeCalendar: start and end must not be nil")
	}
	if st == nil {
		st = NewCalendarState(*start)
	}
	// effectiveEnd 综合 pending 状态给出用于高亮/范围判断的终点（可能是悬停预览）。
	effectiveEnd := func() (time.Time, bool) {
		if st.pending && st.hasHover {
			return start2end(*start, st.hover)
		}
		if !st.pending && !end.IsZero() {
			return *end, true
		}
		return time.Time{}, false
	}
	isInRange := func(day time.Time) bool {
		if st.pending {
			e, ok := effectiveEnd()
			if !ok {
				return sameDay(day, *start)
			}
			return between(day, *start, e)
		}
		if end.IsZero() {
			return false
		}
		return between(day, *start, *end)
	}
	isEndpoint := func(day time.Time) bool {
		if sameDay(day, *start) {
			return true
		}
		if e, ok := effectiveEnd(); ok && sameDay(day, e) {
			return true
		}
		return false
	}
	return renderCalendar(c, o, st, func(day time.Time, _ bool) (bool, bool, func()) {
		pick := func() {
			if !st.pending {
				*start, *end = startOfDay(day), time.Time{}
				st.pending = true
				return
			}
			// 已有起点：这次点击作为终点，按先后排序。
			lo, hi := order(startOfDay(day), *start)
			*start, *end = lo, hi
			st.pending, st.hasHover = false, false
		}
		return isEndpoint(day), isInRange(day), pick
	}, func() *time.Time { return start }, isInRange, isEndpoint)
}

// order 返回按时间先后的两个日期。
func order(a, b time.Time) (time.Time, time.Time) {
	if a.After(b) {
		return b, a
	}
	return a, b
}

// start2end 返回给定起点与任意点排序后的终点。
func start2end(s, e time.Time) (time.Time, bool) {
	lo, hi := order(startOfDay(s), startOfDay(e))
	_ = lo
	return hi, true
}

// between 判断 day 是否落在 [a, b]（含端点，按先后自动排序）。
func between(day, a, b time.Time) bool {
	lo, hi := order(startOfDay(a), startOfDay(b))
	d := startOfDay(day)
	return !d.Before(lo) && !d.After(hi)
}
