package color

import (
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// popover shows MyGo's picker for value below anchor.
//
// 弹层里改的是信号；调用方的颜色指针在每次变化时一并写回。
func popover(anchor ui.Element, open *ui.Signal[bool], col *ui.Signal[s.Color], value *s.Color, picked func()) {
	ui.Popover(anchor, open, func(panel ui.Element) {
		ui.ColorPicker(col).OnChange(func() {
			*value = col.Peek()
			if picked != nil {
				picked()
			}
			anchor.SetChanged()
		})
	})
}

// triple lays out three number inputs over vals.
//
// 1.0 的输入件吃信号：三格各有自己的信号，改一格就写回三格再合成颜色交给 col；
// 颜色从别处变（取色器、外部换了颜色）时，Watch 把三格拉回来。
func triple(names [3]string, col *ui.Signal[s.Color], vals *ui.Signal[[3]float64], his, steps [3]float64, build func([3]float64) s.Color, changed func()) {
	for i := range names {
		ui.Field(names[i], func() {
			// NumberInput 会把格式化的文本回写信号；只给它显示精度的数，原始分量仍由 vals 保管。
			_, frac, _ := strings.Cut(strconv.FormatFloat(steps[i], 'f', -1, 64), ".")
			scale := math.Pow10(len(frac))
			shown := func(v float64) float64 { return math.Round(v*scale) / scale }
			cell := ui.NewSignal(shown(vals.Peek()[i]))
			ui.Watch(func() float64 { return vals.Get()[i] }, func(v, _ float64) { cell.Set(shown(v)) })
			ui.NumberInput(cell, 0, his[i], steps[i]).OnChange(func() {
				v := vals.Peek()
				if cell.Peek() == shown(v[i]) {
					return
				}
				v[i] = cell.Peek()
				// 先写三格再合成：kept 用它判断这次颜色变化是不是三格自己造的。
				vals.Set(v)
				was, next := col.Peek(), build(v)
				col.Set(next)
				if next != was {
					changed()
				}
				sound.Play(sound.Tick)
			})
		}).Key(i)
	}
}

// tracked keeps a component's color in a signal and writes it back to the
// caller's pointer as it changes.
func tracked(root ui.Element, value *s.Color, name string) (*ui.Signal[s.Color], func()) {
	col := kit.MirrorPtr(value)
	// 镜像负责双向同步；通知只由输入事件发出，初始化与宿主换色都不能冒充用户编辑。
	return col, func() {
		ui.Flush()
		root.SetChanged()
		kit.Log(name, "changed")
	}
}

// kept holds the three numbers the inputs show; col is what they make.
//
// 1.0 下颜色只是三格的像，数字才是权威：灰没有色相、sRGB 之外的色度会被夹掉，
// 从颜色回算就把用户刚输的东西磨没了（灰色里丢色相、0.37 的色度回读成边界值）。
// 所以只在颜色从别处变时回算，且合成得的颜色原样回来时不回算，免得自己的写回也磨掉数字。
func kept(col *ui.Signal[s.Color], split func(s.Color) [3]float64, build func([3]float64) s.Color) *ui.Signal[[3]float64] {
	vals := ui.NewSignal(split(col.Peek()))
	ui.Watch(col.Get, func(c s.Color, _ s.Color) {
		if build(vals.Peek()) == c {
			return
		}
		vals.Set(split(c))
	})
	return vals
}
