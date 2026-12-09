package chart

import "github.com/egoist/mygo/ui"

// WeekdayBarsOptions 用于配置 WeekdayBars。
type WeekdayBarsOptions struct {
	// Height 为图表高度；零则用默认。
	Height float32
	// Format 打印数值；空则用 "%g"。
	Format string
	// Days names Monday to Sunday; English when empty.
	Days [7]string
}

// WeekdayBars sets each week's bar side by side per weekday.
func WeekdayBars(label string, weeks []Series, at *int, o WeekdayBarsOptions) ui.Element {
	english := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	for i := range o.Days {
		def(&o.Days[i], english[i])
	}
	return grouped("WeekdayBars", label, o.Days[:], weeks, at, LineOptions{Height: o.Height, Format: o.Format})
}
