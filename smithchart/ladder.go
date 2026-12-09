package smithchart

// 图表绘制的四架阶梯：各族先看调用方列表、再看自身密度，
// 从而单独绘制、抽稀或省略一族而不影响其余族的选取。
// 绘制、标号与吸附都读这四架，保证曲线、其数字与交叉吸附
// 始终同意哪些梯级存在。

// resistance 与 reactance 是网格所绘电阻环：调用方列出则用其值，
// 否则用 Density 给出的环；Thin 时在轴两端裁短。
// 梯级间距按所绘 disk 上的半径量，缩放越界或缩小时
// 图表会按当前显示尺寸自行抽稀。
func (ch *chart) resistance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.Resistance
	if vals == nil {
		vals = ch.props.Grid.Density.Resistance()
	}
	if ch.props.Grid.Thin {
		vals = thinResistance(vals, d.R, figureGap(pal))
	}
	return vals
}

func (ch *chart) reactance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.Reactance
	if vals == nil {
		vals = ch.props.Grid.Density.Reactance()
	}
	if ch.props.Grid.Thin {
		vals = thinReactance(vals, d.R, figureGap(pal))
	}
	return vals
}

// admittanceResistance 与 admittanceReactance 是第二网络的同一两族，
// 即第一族翻转：电导环即反向持有的电阻环，故取值仍来自
// 同一阶梯——调用方列出则用其值，否则用 AdmittanceDensity。
// 第二网络用相同 Thin 规则，拥挤来自曲线本身而非朝向。
func (ch *chart) admittanceResistance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.Conductance
	if vals == nil {
		vals = ch.props.Grid.AdmittanceDensity.Resistance()
	}
	if ch.props.Grid.Thin {
		vals = thinResistance(vals, d.R, figureGap(pal))
	}
	return vals
}

func (ch *chart) admittanceReactance(pal Palette, d disk) []float64 {
	vals := ch.props.Grid.Susceptance
	if vals == nil {
		vals = ch.props.Grid.AdmittanceDensity.Reactance()
	}
	if ch.props.Grid.Thin {
		vals = thinReactance(vals, d.R, figureGap(pal))
	}
	return vals
}
