package chart

import "github.com/egoist/mygo/ui"

// PieOptions 用于配置 Pie。
type PieOptions struct {
	// Size is the pie's width; zero gives the default.
	Size float32
	// Format 打印数值；空则用 "%g"。
	Format string
}

// Pie slices a circle; the chosen slice lifts.
func Pie(label string, names []string, vs []float64, at *int, o PieOptions) ui.Element {
	return pies(label, names, vs, at, o.Size, 0, o.Format, "Pie", nil)
}
