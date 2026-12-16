package tmaitools

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorToolOptions 是色值工具的说法位。
type ColorToolOptions struct {
	// Input 是那一格输入框的标题；Swatch 是色块的无障碍名——块上没有字，那一句是它
	// 唯一的名字（图标规范 A 档：可以只挂在 tooltip 上，但不能不存在）。
	Input, Swatch string
	// Hex/RGB/HSL/CSS/Luminance 是五行读数的标签；Alpha 是那一行透明读数，只在真透明时出现。
	Hex, RGB, HSL, CSS, Luminance, Alpha string
	// Copy 是每行末尾那颗钮的字，Bad 是「这么写不是一个颜色」。
	Copy, Bad string
	// Hint 是那一句「认哪些写法」的说明，留空就不摆。
	Hint string
}

// colorHex 把颜色写成输入框里那串字：不透明就是六位十六进制，带透明再补上 alpha 那一对。
//
// 大写而不是小写，与进制、字节序那几件同一条口径；补成八位而不是在六位后面另摆一格，
// 是因为 CSS、Figma 与串口协议文档里的透明色本来就写成一串。
func colorHex(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// colorRGB 是那三个 0–255 的分量，读数与复制都是这一份。
func colorRGB(c s.Color) string { return fmt.Sprintf("%d, %d, %d", c.R, c.G, c.B) }

// alphaText 把 0–255 的 alpha 写成 CSS 那一种 0–1：三位小数四舍五入后去掉尾零，
// 于是 128 是 "0.502" 而不是 "0.5020"——贴回样式表的那一串要像人手写的。
func alphaText(a uint8) string {
	f := math.Round(float64(a)/255*1000) / 1000
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// colorCSS 写成能直接贴回样式表的那一句。不透明时走 rgb()：多写一个 1 上去，
// diff 里就多出三行与这次改动无关的透明通道。
func colorCSS(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("rgb(%d, %d, %d)", c.R, c.G, c.B)
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, alphaText(c.A))
}

// rgbToHsl 把 0–255 的三色换成色相（度）、饱和度与明度（都取 0–1）。
//
// 走的是标准那条：明度取极值中点，饱和度是差值除以「离两端较近的那一段」，色相看最长
// 的那一段落在哪条边上。饱和度那个分母在 l=0.5 时是 1，在黑白两端退化成 0——而 d 此时
// 也必然是 0，所以上面先按 d==0 直接返回，不会走到除零。
func rgbToHsl(r, g, b uint8) (h, sl, l float64) {
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	mx, mn := math.Max(rf, math.Max(gf, bf)), math.Min(rf, math.Min(gf, bf))
	l = (mx + mn) / 2
	d := mx - mn
	if d == 0 {
		return 0, 0, l
	}
	sl = d / (1 - math.Abs(2*l-1))
	switch mx {
	case rf:
		h = math.Mod((gf-bf)/d, 6)
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, sl, l
}

// colorHSL 写成「204°, 77%, 47%」。各档取整：小数点后那几位在这张色板上读不出来，
// 而没人往样式表里写 76.9231%。灰色没有色相，那一位就落在 0°，与 CSS 的写法一致。
func colorHSL(c s.Color) string {
	h, sl, l := rgbToHsl(c.R, c.G, c.B)
	return fmt.Sprintf("%.0f°, %.0f%%, %.0f%%", h, sl*100, l*100)
}

// colorLuminance 是 WCAG 那条相对亮度：先按 sRGB 反伽马化成线性分量，再按人眼敏感度加权。
//
// 摆它出来是为了对比度——挑字色的时候「看着挺亮」不算数，0.18 与 0.72 才算。
func colorLuminance(c s.Color) float64 {
	lin := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.04045 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// colorLumText 那一份读数留三位小数：再短就把「勉强够」与「刚好不够」并成一个数。
func colorLumText(c s.Color) string { return fmt.Sprintf("%.3f", colorLuminance(c)) }

// parseColor 认两种写法：十六进制的 3/4/6/8 位（整段交给 style.ParseHex，与库里其余
// 颜色件共用同一个判据），以及 CSS 的 rgb()/rgba() 函数式。
//
// 收函数式不是为了显得齐全，而是因为 CSS 那一行读数写的正是它——把人刚读到的那串贴回
// 输入框却报「不是颜色」，等于面板不许人抄自己。百分数、斜杠分隔与颜色名都不认：那三类
// 各自要一套上下文才解得开（相对谁、在哪个色彩空间），在这里猜只会给出第二个真相。
func parseColor(text string) (s.Color, error) {
	t := strings.TrimSpace(text)
	low := strings.ToLower(t)
	if !strings.HasPrefix(low, "rgb(") && !strings.HasPrefix(low, "rgba(") {
		return s.ParseHex(t)
	}
	// 两枚前缀各剥一次，剥不着的那次是空操作，所以不必先判是哪一种写法。
	body, ok := strings.CutSuffix(strings.TrimPrefix(strings.TrimPrefix(low, "rgba("), "rgb("), ")")
	if !ok {
		return s.Color{}, fmt.Errorf("tmaitools: unclosed rgb()")
	}
	fs := strings.Split(body, ",")
	if len(fs) < 3 || len(fs) > 4 {
		return s.Color{}, fmt.Errorf("tmaitools: rgb() wants three or four parts")
	}
	var v [3]uint8
	for i := range v {
		n, err := strconv.Atoi(strings.TrimSpace(fs[i]))
		if err != nil || n < 0 || n > 255 {
			return s.Color{}, fmt.Errorf("tmaitools: channel %d is out of range", i)
		}
		v[i] = uint8(n)
	}
	a := uint8(255)
	if len(fs) == 4 {
		f, err := strconv.ParseFloat(strings.TrimSpace(fs[3]), 64)
		if err != nil || f < 0 || f > 1 {
			return s.Color{}, fmt.Errorf("tmaitools: alpha is not a number between 0 and 1")
		}
		a = uint8(math.Round(f * 255))
	}
	return s.RGBA(v[0], v[1], v[2], float32(a)/255), nil
}

// ColorTool 把一个颜色同时摆成十六进制、RGB、HSL、CSS 与相对亮度。
//
// value 归宿主，存的就是那一份颜色；输入框是唯一的入口，五（六）行都是现算的读数，
// 没有一行写回宿主。只做「一处输入、多处读数」而不是每行都能改：三格 RGB、三格 HSL
// 与一格 HEX 各当一个入口，就会有六个真相——改了色相该不该动饱和度，答案取决于谁先动。
//
// 色块画的是宿主那份颜色而不是框里正在打的那串字：打到 "#12" 还不成一个颜色，
// 屏上该继续显示上一个认得的色，而不是突然黑给你看。带透明时多出一行 Alpha，
// 不透明时它不占地方——绝大多数颜色本来就没有透明通道。
func ColorTool(label string, value *s.Color, o ColorToolOptions) ui.Element {
	if label == "" || value == nil {
		panic(fmt.Sprintf("tmaitools: ColorTool %q needs a label and a bound color", label))
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	word(&o.Input, "Hex or rgb()")
	word(&o.Swatch, "Color")
	word(&o.Hex, "Hex")
	word(&o.RGB, "RGB")
	word(&o.HSL, "HSL")
	word(&o.CSS, "CSS")
	word(&o.Luminance, "Luminance")
	word(&o.Alpha, "Alpha")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a color I can read")

	col := kit.MirrorPtr(value)
	// 框里的草稿是页面态：它是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	text := ui.NewSignal(colorHex(*value))
	bad := ui.NewSignal("")
	ui.Watch(col.Get, func(v, _ s.Color) {
		text.Set(colorHex(v))
		bad.Set("")
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center)).
					Children(func() {
						// DynamicOn 而不是把颜色存进一个 Element：块要跟着宿主那份色走，
						// 而 Element 出了这一帧就不作数。无障碍名带上当前那串十六进制，
						// 读屏念得出「这是 #FF8000 那块色」而不是只念到「Color」。
						ui.DynamicOn(col.Get, func(v s.Color) {
							ui.Box().Key("tmaitools-color-swatch").Label(o.Swatch+" "+colorHex(v)).
								Tooltip(colorHex(v)).
								Style(s.Width(t.Space(14)), s.Height(t.Space(9)), s.Shrink(0),
									s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
									s.Background(v))
						})
						in := fieldText(text, o.Input)
						in.OnChange(func() {
							v, err := parseColor(text.Peek())
							if err != nil {
								bad.Set(o.Bad)
								return
							}
							// 只写回宿主那一份：上面那条 Watch 会把规范形态的字放回框里，
							// 于是 "#f80" 落回 "#FF8800"，读数与复制用的是同一个颜色。
							col.Set(v)
							bad.Set("")
						})
					})
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			readout(o.Hex, func() string { return colorHex(col.Get()) }, o.Copy)
			readout(o.RGB, func() string { return colorRGB(col.Get()) }, o.Copy)
			readout(o.HSL, func() string { return colorHSL(col.Get()) }, o.Copy)
			readout(o.CSS, func() string { return colorCSS(col.Get()) }, o.Copy)
			readout(o.Luminance, func() string { return colorLumText(col.Get()) }, o.Copy)
			// 条件里也得是 Get：透明不透明一变，这一行要进出，而 body 里的读数同样现取，
			// 免得翻进来时读到的是装配那一轮的颜色。
			ui.Show(func() bool { return col.Get().A != 255 }, func() {
				readout(o.Alpha, func() string { return alphaText(col.Get().A) }, o.Copy)
			})
		})
	})
	return root
}
