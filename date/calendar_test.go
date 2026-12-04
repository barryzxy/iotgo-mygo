package date

import (
	"testing"
	"time"
)

func d(y int, m time.Month, day int) time.Time {
	return time.Date(y, m, day, 0, 0, 0, 0, time.Local)
}

func TestGridDays(t *testing.T) {
	// 2024 年 2 月：29 天（闰年），周日起始。
	days := gridDays(d(2024, time.February, 1), time.Sunday)
	if len(days) != 42 {
		t.Fatalf("want 42 cells, got %d", len(days))
	}
	// 首格应是当月 1 号所在周（周日起）的第一天：2024-02-01 是周四，首日为 1 月 28 日。
	if days[0].Month() != time.January || days[0].Day() != 28 {
		t.Errorf("grid start = %v, want Jan 28", days[0])
	}
	// 2 月 1 号应出现在网格里。
	found := false
	for _, x := range days {
		if sameDay(x, d(2024, time.February, 1)) {
			found = true
		}
	}
	if !found {
		t.Error("Feb 1 not present in grid")
	}
	// 覆盖整月最后一天。
	lastPresent := false
	for _, x := range days {
		if sameDay(x, d(2024, time.February, 29)) {
			lastPresent = true
		}
	}
	if !lastPresent {
		t.Error("Feb 29 (leap) not present in grid")
	}
}

func TestGridDaysMondayFirst(t *testing.T) {
	// 周一起始：首格应为周一。
	days := gridDays(d(2024, time.March, 1), time.Monday)
	if days[0].Weekday() != time.Monday {
		t.Errorf("first cell weekday = %v, want Monday", days[0].Weekday())
	}
}

func TestAddMonths(t *testing.T) {
	// 1/31 +1 月应钳到 2 月末，而非滚到 3 月。
	got := addMonths(d(2024, time.January, 31), 1)
	if got.Month() != time.February || got.Day() != 29 {
		t.Errorf("addMonths 1/31+1 = %v, want Feb 29 (leap)", got)
	}
	// 跨年。
	got = addMonths(d(2024, time.November, 15), 3)
	if got.Year() != 2025 || got.Month() != time.February {
		t.Errorf("cross-year add = %v, want 2025-02", got)
	}
	// 负向。
	got = addMonths(d(2024, time.March, 10), -1)
	if got.Month() != time.February || got.Day() != 10 {
		t.Errorf("back add = %v", got)
	}
}

func TestClampDay(t *testing.T) {
	min, max := d(2024, time.January, 10), d(2024, time.January, 20)
	if got := clampDay(d(2024, time.January, 5), &min, &max); !sameDay(got, min) {
		t.Errorf("clamp below = %v, want min", got)
	}
	if got := clampDay(d(2024, time.January, 25), &min, &max); !sameDay(got, max) {
		t.Errorf("clamp above = %v, want max", got)
	}
	if got := clampDay(d(2024, time.January, 15), &min, &max); !sameDay(got, d(2024, time.January, 15)) {
		t.Errorf("clamp inside changed value: %v", got)
	}
	// nil 边界不钳制。
	if got := clampDay(d(2020, time.May, 1), nil, nil); !sameDay(got, d(2020, time.May, 1)) {
		t.Error("nil bounds should not clamp")
	}
}

func TestWithinBounds(t *testing.T) {
	min, max := d(2024, time.January, 10), d(2024, time.January, 20)
	if !withinBounds(d(2024, time.January, 10), &min, &max) {
		t.Error("min edge should be within")
	}
	if withinBounds(d(2024, time.January, 9), &min, &max) {
		t.Error("before min should be out")
	}
	if withinBounds(d(2024, time.January, 21), &min, &max) {
		t.Error("after max should be out")
	}
}

func TestWeekEdges(t *testing.T) {
	// 2024-03-13 是周三，周一起始时本周首日为 3-11，周末为 3-17。
	wed := d(2024, time.March, 13)
	if got := startOfWeek(wed, time.Monday); !sameDay(got, d(2024, time.March, 11)) {
		t.Errorf("startOfWeek = %v, want Mar 11", got)
	}
	if got := endOfWeek(wed, time.Monday); !sameDay(got, d(2024, time.March, 17)) {
		t.Errorf("endOfWeek = %v, want Mar 17", got)
	}
}

func TestEnsureMonth(t *testing.T) {
	view := d(2024, time.March, 1)
	// 同月不变。
	if got := ensureMonth(view, d(2024, time.March, 15)); !got.Equal(view) {
		t.Errorf("same month changed view: %v", got)
	}
	// 跨月切到游标月。
	if got := ensureMonth(view, d(2024, time.April, 2)); got.Month() != time.April {
		t.Errorf("cross month view = %v", got)
	}
}

func TestBetween(t *testing.T) {
	a, b := d(2024, time.January, 5), d(2024, time.January, 10)
	if !between(d(2024, time.January, 7), a, b) {
		t.Error("middle should be between")
	}
	if !between(a, b, a) {
		t.Error("order-independent between failed")
	}
	if between(d(2024, time.January, 11), a, b) {
		t.Error("after range should not be between")
	}
}

func TestParseFormatDate(t *testing.T) {
	if FormatDate(d(2024, time.January, 5)) != "2024-01-05" {
		t.Error("FormatDate ISO wrong")
	}
	if FormatDate(time.Time{}) != "" {
		t.Error("zero date should format empty")
	}
	for _, in := range []string{"2024-01-05", "2024/01/05", "01/05/2024", "1/5/2024", "20240105"} {
		v, ok := ParseDate(in)
		if !ok || v.Year() != 2024 || v.Month() != time.January || v.Day() != 5 {
			t.Errorf("ParseDate(%q) = %v,%v want 2024-01-05", in, v, ok)
		}
	}
	if _, ok := ParseDate("not a date"); ok {
		t.Error("invalid should fail")
	}
	if _, ok := ParseDate(""); ok {
		t.Error("empty should fail")
	}
}

func TestParseFormatTime(t *testing.T) {
	if FormatTime(time.Date(2024, 1, 1, 9, 5, 0, 0, time.Local)) != "09:05" {
		t.Error("FormatTime wrong")
	}
	v, ok := ParseTime("9:05")
	if !ok || v.Hour() != 9 || v.Minute() != 5 {
		t.Errorf("ParseTime 9:05 = %v,%v", v, ok)
	}
	if _, ok := ParseTime("25:00"); ok {
		t.Error("invalid hour should fail")
	}
	if _, ok := ParseTime("12:99"); ok {
		t.Error("invalid minute should fail")
	}
}

func TestMergeInto(t *testing.T) {
	base := time.Date(2024, time.March, 10, 8, 30, 0, 0, time.Local)
	// 时间字段只改时分，保留日期。
	var dst = base
	mergeInto(&dst, time.Date(0, 1, 1, 14, 45, 0, 0, time.Local), true)
	if dst.Year() != 2024 || dst.Month() != time.March || dst.Day() != 10 || dst.Hour() != 14 || dst.Minute() != 45 {
		t.Errorf("time merge wrong: %v", dst)
	}
	// 日期字段整体替换。
	mergeInto(&dst, d(2025, time.June, 1), false)
	if !sameDay(dst, d(2025, time.June, 1)) {
		t.Errorf("date merge wrong: %v", dst)
	}
}

func TestLocaleLabels(t *testing.T) {
	en := English()
	if en.monthName(time.January) != "January" {
		t.Error("English month name wrong")
	}
	if en.weekLabels()[0] != "Sun" {
		t.Errorf("English week labels start = %q", en.weekLabels()[0])
	}
	zh := Chinese()
	if zh.monthName(time.March) != "三月" {
		t.Error("Chinese month name wrong")
	}
	// 中文周一起始，首标签应是 "一"。
	if zh.weekLabels()[0] != "一" {
		t.Errorf("Chinese week labels start = %q", zh.weekLabels()[0])
	}
}
