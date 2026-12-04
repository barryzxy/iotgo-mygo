package components

// slider.go 是表单里「拖一下定个数值」的那几件：单旋钮滑块与双旋钮区间滑块。
//
// 都直接用 MyGo 原生的（ui.Slider / ui.RangeSlider），不在这里重画轨道与旋钮。
// 原生那条已经按 c.Theme() 画填充与刻度、给读屏 slider 角色和 0~100 的取值、
// 键盘左右/Home/End 与「按 step 吸附」都是现成的；外壳要重画就得换成
// ui.SliderBase（一个没有长相的滑块），换来的是竖向——代价是旋钮的按下放大、
// 焦点环、失焦变灰全得自己实现一遍。本库因此只做横向：竖向滑块目前没有需求，
// 等真需要时再单独立一个函数，而不是在这里塞一个「Vertical 只对某几个组合生效」
// 的参数（区间滑块本来就没有竖向，加上去只会变成一组自相矛盾的选项）。
//
// 外壳补的是本库才有的那几件事：Min/Max 零值收成 0~100、把 Label 与当前值排成
// 一行（值走 theme 的等宽数字，拖动时不会左右抖）、按 step 推小数位、以及
// 说明与错误行——这些都交给 input.go 的 fieldShell（Bare 档，不画输入框那层卡片）。

import (
	"cmp"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// SliderProps 配置滑块。零值是一条 0~100、可拖到任意值的横向滑条。
type SliderProps struct {
	// Label 是这条滑块在调什么：既是画在上方的字段名，也是读屏念到的名字。
	// 空时读屏只会念「滑块」，所以表单里应当给。
	Label string
	// Help 是滑块下方的次要说明；有 Error 时不显示。
	Help string
	// Error 是校验错误文字，非空则改画错误行。
	Error string
	// Required 在 Label 后加「*」，与 Input 的必填语义一致。
	Required bool
	// Min、Max 是区间。两个都留 0 表示 0~100；Max 不大于 Min 时抬到 Min+1，
	// 免得宿主算错区间时拖出个 NaN。
	Min, Max float64
	// Step 大于 0 时按它吸附取值，并让原生在轨道上画刻度；0 表示连续，
	// 键盘按百分之一区间移动。
	Step float64
	// ShowValue 在 Label 同一行右边显示当前值。空 Format 时按 Step 推小数位。
	ShowValue bool
	// Format 覆盖那段读数，收到的是当前值本身（不是比例）。写「42 kB」「3 天」
	// 这类靠它。
	Format func(value float64) string
	// Disabled 禁止拖动，整块转弱。
	Disabled bool
	// Width 固定宽度（DIP）；0 表示撑满父容器。
	Width float32
	// OnChange 在值变化时调用（拖动过程中会连续调用）。
	OnChange func()
}

// Slider 绘制一个单旋钮滑块，值绑定 *value。
//
// 返回的是外壳容器；值由 MyGo 直接写回 *value，宿主在 OnChange 里读它即可。
// 调用前需 c.Key 给予稳定身份。
func Slider(c *ui.Context, value *float64, p SliderProps) ui.Element {
	if value == nil {
		panic("components.Slider: value must not be nil")
	}
	lo, hi := SliderBounds(p.Min, p.Max)
	f := sliderFormatter(p.Format, p.Step)
	return sliderShell(c, p, func() string { return f(*value) }, func() ui.Element {
		return sliderKnob(c, value, lo, hi, p)
	})
}

// RangeSlider 绘制一个双旋钮区间滑块，两端分别绑定 *low 与 *high。
//
// 原生保证两个旋钮不会交叉，因此不需要在这里补排序。读屏看到的是两个滑块，
// 名字是 Label 加「minimum」「maximum」。
// 调用前需 c.Key 给予稳定身份。
func RangeSlider(c *ui.Context, low, high *float64, p SliderProps) ui.Element {
	if low == nil || high == nil {
		panic("components.RangeSlider: low and high must not be nil")
	}
	lo, hi := SliderBounds(p.Min, p.Max)
	f := sliderFormatter(p.Format, p.Step)
	// 区间没有「一个」值可显示，读数写成「下 – 上」。用 en dash 而不是减号：
	// 两者宽度不同，减号在小字号里容易被读成负号。
	read := func() string { return f(*low) + " – " + f(*high) }
	return sliderShell(c, p, read, func() ui.Element {
		el := ui.RangeSlider(c, low, high, lo, hi, p.Step).
			Label(cmp.Or(p.Label, "Value")).AlignSelf(ui.Stretch)
		if p.Disabled {
			el.Disabled(true)
		}
		if p.Help != "" {
			el.Description(p.Help)
		}
		if p.Error != "" {
			el.Error(p.Error)
		}
		if el.Changed() && p.OnChange != nil {
			p.OnChange()
		}
		return el
	})
}

// sliderShell 把「标签（+读数） + 滑块」这一段搭出来。make 交出原生控件，read
// 返回当下该念的那段文字，于是单旋钮与区间共用同一份外壳、同一套参数校验，
// 各自的读数规则留在自己那一处。
func sliderShell(c *ui.Context, p SliderProps, read func() string, make func() ui.Element) ui.Element {
	pal := theme.Palette(c)
	var after func()
	if p.ShowValue {
		// read 是个函数而不是算好的字符串：这样读数与滑块读的是同一个 *value，
		// 不管是拖动的还是宿主从程序里改的，两边都跟上。
		after = func() {
			ui.Text(c, read()).Shrink(0).FontSize(theme.FontSize(c, .9)).
				FontFeatures("tnum").TextColor(pal.MutedForeground)
		}
	}
	return fieldShell(c, fieldProps{
		Label: p.Label, Help: p.Help, Error: p.Error, Required: p.Required,
		Width: p.Width, Disabled: p.Disabled, Bare: true, AfterLabel: after,
	}, func(row ui.Element, st *fieldState) {
		el := make()
		st.Focused = el.Focused()
		st.Hovered = el.Hovered()
	})
}

// sliderKnob 画单旋钮那条原生滑块，并把可选参数一件件补上。
func sliderKnob(c *ui.Context, value *float64, lo, hi float64, p SliderProps) ui.Element {
	el := ui.Slider(c, value, lo, hi).AlignSelf(ui.Stretch).
		Label(cmp.Or(p.Label, "Value"))
	if p.Step > 0 {
		// 同时做两件事：拖动与键盘按它吸附，并在轨道上画出刻度。
		el.Step(p.Step)
	}
	if p.Disabled {
		el.Disabled(true)
	}
	if p.Help != "" {
		el.Description(p.Help)
	}
	if p.Error != "" {
		el.Error(p.Error)
	}
	if el.Changed() && p.OnChange != nil {
		p.OnChange()
	}
	return el
}

// SliderBounds 把宿主给的区间收成能用的一档：两端都是 0 时按最常见的 0~100，
// 上端不大于下端时抬到下端 +1（原生算比例要除以 hi-lo，区间为 0 会拖出 NaN）。
func SliderBounds(min, max float64) (float64, float64) {
	if min == 0 && max == 0 {
		return 0, 100
	}
	if max <= min {
		return min, min + 1
	}
	return min, max
}

// sliderFormatter 决定读数怎么写：宿主给了 Format 就听宿主的，否则按 Step 推
// 小数位——步长 1 念整数，步长 0.05 念两位，步长为 0（连续）念到两位为止但不
// 补无意义的零。
func sliderFormatter(format func(float64) string, step float64) func(float64) string {
	if format != nil {
		return format
	}
	if step > 0 {
		d := numberDecimals(step)
		return func(v float64) string { return strconv.FormatFloat(v, 'f', d, 64) }
	}
	return func(v float64) string {
		return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	}
}

// numberDecimals 数出一个步长要几位小数才写得下：0.1 一位、0.05 两位、5 零位。
// 步长大于等于 1 或不是有限数时返回 0，免得宿主传了 NaN 就把读数写成
// 「NaN.0000000000」。
func numberDecimals(step float64) int {
	if !(step > 0) || step >= 1 || math.IsInf(step, 0) {
		return 0
	}
	for d := 0; d < 12; d++ {
		scaled := step * math.Pow(10, float64(d))
		if math.Abs(scaled-math.Round(scaled)) < 1e-9 {
			return d
		}
	}
	return 12
}
