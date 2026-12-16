package tmaitools

import (
	"fmt"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IEEEClass 是一颗单精度位串落进的那一档。
type IEEEClass int

// 那五档，按 IEEE 754 的分类来：指数全 0 是零与非规格化，全 1 是无穷与 NaN。
const (
	IEEEZero IEEEClass = iota
	IEEESubnormal
	IEEENormal
	IEEEInfinite
	IEEENaN
)

// String 是那一档的英文名，只在宿主没给 FormatClass 时露面。
func (k IEEEClass) String() string {
	switch k {
	case IEEESubnormal:
		return "subnormal"
	case IEEENormal:
		return "normalized"
	case IEEEInfinite:
		return "infinity"
	case IEEENaN:
		return "NaN"
	}
	return "zero"
}

// ieeeSign 取符号位，1 是负。
func ieeeSign(bits uint32) uint32 { return bits >> 31 }

// ieeeExp 取那 8 位指数（带偏移的原样），越界的位当作 0。
func ieeeExp(bits uint32) int { return int(bits>>23) & 0xFF }

// ieeeFrac 取那 23 位小数部分。
func ieeeFrac(bits uint32) uint32 { return bits & 0x7FFFFF }

// ieeeClass 按指数与小数段把位串归类，规则照 754 原文而不是看浮点数：
// NaN 与 ±0 在 == 上都不等于自己，靠数值判会一路走偏。
func ieeeClass(bits uint32) IEEEClass {
	exp, frac := ieeeExp(bits), ieeeFrac(bits)
	switch {
	case exp == 0 && frac == 0:
		return IEEEZero
	case exp == 0:
		return IEEESubnormal
	case exp == 0xFF && frac == 0:
		return IEEEInfinite
	case exp == 0xFF:
		return IEEENaN
	}
	return IEEENormal
}

// ieeePower 给出这一串实际代表的 2 的幂：规格化数减掉偏移，非规格化与零钉在 -126。
//
// 不是 -127：754 把非规格化数的指数当作最小规格化值那一个，小数段只是不再补前导的 1。
// 报错了这一个数，整串非规格化读数就集体差一倍。
func ieeePower(bits uint32) int {
	if e := ieeeExp(bits); e > 0 {
		return e - 127
	}
	return -126
}

// ieeeRole 给第 i 位一个名字：符号位、指数第几位、小数第几位。
//
// 三个词都由宿主给——每一格都靠它做无障碍名，屏幕上那一个 0 或 1 念不出它是谁。
// 编号从 0 起，与位序同一个数法：31 是符号，30..23 是指数，22..0 是小数。
func ieeeRole(sign, exp, frac string, i int) string {
	switch {
	case i == 31:
		return sign
	case i >= 23:
		return fmt.Sprintf("%s %d", exp, i-23)
	}
	return fmt.Sprintf("%s %d", frac, i)
}

// fmtFloat 把浮点数写成最短的那个十进制串。
func fmtFloat(f float32) string { return strconv.FormatFloat(float64(f), 'g', -1, 32) }

// IEEE754ToolOptions 是浮点位工具的说法位。
type IEEE754ToolOptions struct {
	// Input 是十进制输入框的标题，Bits 是那三十二格的标题。
	Input, Bits string
	// Sign/Exponent/Fraction 是三个段的名字，逐位再挂上序号。
	Sign, Exponent, Fraction string
	// Hex/Power/Value 是三行读数的标签，Class 是那一档分类的标签。
	Hex, Power, Value, Class string
	// Clear/Fill 抹掉与置满整串位，Copy 是每行末尾那颗钮的字，Bad 是「这串数读不出来」。
	Clear, Fill, Copy, Bad string
	// FormatClass 说出位串属于哪一档，留空退英文（zero/subnormal/…）。
	//
	// 做成函数而不是五个词的数组：分类是四五种固定状态，宿主一句 switch 就写完，
	// 比给一张按下标数的表更难用错，也不会因为少填一档而念出个空串。
	FormatClass func(IEEEClass) string
}

// IEEE754Tool 把一颗单精度浮点数摊成三十二位，点一格翻一格。
//
// value 归宿主：件不存副本，换页重装看见的还是宿主那份。清掉整串位是 +0，置满是 NaN
// ——它们都是合法的位串，所以这两颗不改数值范围而改分类，读数那一行会如实说出变成了哪一档。
// 只覆盖单精度：双精度的小数段有 52 位，摆成格子会挤满一整屏，那是另一件工具的事。
func IEEE754Tool(label string, value *float32, o IEEE754ToolOptions) ui.Element {
	if label == "" || value == nil {
		panic(fmt.Sprintf("tmaitools: IEEE754Tool %q needs a label and a bound number", label))
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	word(&o.Input, "Decimal")
	word(&o.Bits, "Bits")
	word(&o.Sign, "Sign")
	word(&o.Exponent, "Exp")
	word(&o.Fraction, "Frac")
	word(&o.Hex, "Hex")
	word(&o.Power, "Power")
	word(&o.Value, "Value")
	word(&o.Class, "Class")
	word(&o.Clear, "Clear")
	word(&o.Fill, "Fill")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number")

	// 镜像的是位串而不是那颗 float32：NaN 不等于自己，轮询会每帧都判成「宿主改了」，
	// 三十几格位与五行读数于是每帧重算一遍（两秒 128 次，位串那一份只跑一次）。
	// 画面上看不出差别——文本相同就不必重画——省下来的是白算的绑定。位串是 uint32，== 说得准。
	bits := kit.Mirror(func() uint32 { return math.Float32bits(*value) })
	ui.Watch(bits.Get, func(v, _ uint32) { *value = math.Float32frombits(v) })
	// 框里那串是「正在打的字」：只在解析成功时跟着值走，不跟用户抢光标。
	text := ui.NewSignal(fmtFloat(*value))
	bad := ui.NewSignal("")
	ui.Watch(bits.Get, func(v, _ uint32) {
		text.Set(fmtFloat(math.Float32frombits(v)))
		bad.Set("")
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() {
				in := fieldText(text, o.Input)
				in.OnChange(func() {
					f, err := strconv.ParseFloat(text.Peek(), 32)
					if err != nil {
						bad.Set(o.Bad)
						return
					}
					bits.Set(math.Float32bits(float32(f)))
					bad.Set("")
				})
			})
			badNote(bad)
			face(o.Bits, func() {
				// 四行八格，符号位在左上：754 的写法就是 MSB 在最左，寄存器表也这么排。
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
					for row := 3; row >= 0; row-- {
						hi, lo := row*8+7, row*8
						ui.Row().Key(fmt.Sprintf("tmaitools-ieee-%d", row)).
							Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center)).
							Children(func() {
								kit.Muted(fmt.Sprintf("%d–%d", hi, lo)).Style(
									s.Width(t.Space(10)), s.Shrink(0), s.FontSize(t.Rem(0.7)))
								for i := hi; i >= lo; i-- {
									bit := i
									cell(ieeeRole(o.Sign, o.Exponent, o.Fraction, bit),
										func() string {
											if bits.Get()&(1<<uint(bit)) != 0 {
												return "1"
											}
											return "0"
										},
										func() bool { return bits.Get()&(1<<uint(bit)) != 0 },
										t.Space(5),
										func() { bits.Set(bits.Peek() ^ (1 << uint(bit))) })
								}
							})
					}
				})
			})
			// 两颗动作走文字：清零是 +0，全置是 NaN——图标会把「这是抹掉还是这是设成无穷」
			// 变成猜谜，而这两颗按下去改的都是宿主的数。
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				button.Button(o.Clear, button.ButtonOptions{Variant: button.ButtonQuiet, Dense: true}).
					Style(s.Shrink(0)).OnClick(func() { bits.Set(0) })
				button.Button(o.Fill, button.ButtonOptions{Variant: button.ButtonQuiet, Dense: true}).
					Style(s.Shrink(0)).OnClick(func() { bits.Set(^uint32(0)) })
			})
			readout(o.Hex, func() string { return fmt.Sprintf("%08X", bits.Get()) }, o.Copy)
			readout(o.Value, func() string { return fmtFloat(math.Float32frombits(bits.Get())) }, o.Copy)
			readout(o.Power, func() string {
				return fmt.Sprintf("%d (%+d)", ieeeExp(bits.Get()), ieeePower(bits.Get()))
			}, o.Copy)
			// 小数段按十六进制给：23 位写成二进制是 23 个字符，抄出去也没法贴回别处，
			// 而对表的人要的是「这一串跟文档里那个 0x400000 是不是同一个」。
			readout(o.Fraction, func() string { return fmt.Sprintf("%06X", ieeeFrac(bits.Get())) }, o.Copy)
			readout(o.Class, func() string {
				k := ieeeClass(bits.Get())
				if o.FormatClass != nil {
					return o.FormatClass(k)
				}
				return k.String()
			}, o.Copy)
		})
	})
	return root
}
