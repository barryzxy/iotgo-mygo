// density.go 定义控件的纵向密度档：它是主题的一条独立轴，
// 与字号分开——放大字号让文字与控件一起长高，而密度只让控件
// 更高或更矮，文字大小不变。宿主用 Use 发布一档密度，For 就把它
// 折算进 ui.Theme.Spacing，原生控件与本库度量一起跟随。
package theme

// Density 是一档控件纵向密度。零值 DensityDefault 不改变任何度量。
type Density uint8

const (
	// DensityDefault 保持参考度量，倍数为 1。
	DensityDefault Density = iota
	// DensityCompact 收紧控件，适合密集表格与工具条。
	DensityCompact
	// DensitySnug 比默认略高一点。
	DensitySnug
	// DensityRoomy 明显加大高度与间距，适合触屏。
	DensityRoomy
)

// Factor 返回这一档施加到高度与间距上的倍数。
func (d Density) Factor() float32 {
	switch d {
	case DensityCompact:
		return 0.85
	case DensitySnug:
		return 1.1
	case DensityRoomy:
		return 1.25
	default:
		return 1
	}
}

// densityFactor 是发布中的密度对度量施加的倍数。
func densityFactor() float32 { return Metrics().Density.Factor() }
