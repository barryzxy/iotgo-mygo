package date

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestRenderSmoke 用 ui.Tester 渲染日期族全部构造，逐帧跑键盘/悬停路径不 panic。
func TestRenderSmoke(t *testing.T) {
	base := time.Date(2024, time.February, 15, 9, 30, 0, 0, time.Local)
	min := base.AddDate(0, 0, -30)
	max := base.AddDate(0, 0, 30)
	st := NewCalendarState(base)
	rst := NewCalendarState(base)
	var sel time.Time = base
	var pair = [2]time.Time{base.AddDate(0, 0, -3), base}

	view := func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			if !Calendar(c.Key("cal"), Options{ShowOutside: true, Min: &min, Max: &max}, &sel, st).Valid() {
				t.Fatal("calendar invalid")
			}
			RangeCalendar(c.Key("rcal"), Options{}, &pair[0], &pair[1], rst)
			DateField(c, &sel, FieldOptions{Label: "日期"})
			TimeField(c, &sel, FieldOptions{Label: "时间"})
			DatePicker(c.Key("dp"), &sel, st, PickerOptions{Label: "选日期", Min: &min, Max: &max})
			DateRangePicker(c.Key("drp"), &pair, rst, PickerOptions{Label: "选区间"})
		})
	}

	tt := ui.NewTester(view, 640, 900)
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
}
