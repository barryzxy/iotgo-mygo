// Package finance 收的是钱与行情类的组件。
package finance

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func moneyText(value float64, currency string) string {
	c := ui.Current()
	if currency == "" || !finite(value) {
		panic("finance: invalid money")
	}
	o := i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2}
	// 装配期只取一次：区域在窗口打开前就定了，Peek 说明「这里不需要跟着变」。
	return currency + " " + i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), value, o)
}

// ptrValue 把宿主的 *T 镜像成一支双向信号，绑上去的控件才能保持反应：
// ui.Watch 把信号写回指针，每 tick 的轮询把宿主在别处的写送进信号。
// 守卫让自己刚写回的那一笔不反过来顶掉宿主的在途值，卸载后轮询收手。
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("finance: nil " + what + " state")
	}
	sig := ui.NewSignal(*ptr)
	last, alive := *ptr, true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(sig.Get, func(v, _ T) { *ptr, last = v, v })
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := *ptr; v != last && v != sig.Peek() {
			sig.Set(v)
		}
	})
	return sig
}

// ptrBool 是把 ptrValue 用在开关上：一按下去当场就有反应，不必让视图再跑一轮。
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrString 是把 ptrValue 用在文字上，输入框与搜索框绑的就是它。
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrInt 是把 ptrValue 用在下标或计数上。
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// ptrFloat64 是把 ptrValue 用在滑块与步进器拨动的数上。
func ptrFloat64(ptr *float64) *ui.Signal[float64] { return ptrValue(ptr, "float") }

func money(value float64, currency string) ui.Element {
	if currency == "" || !finite(value) {
		panic(fmt.Sprintf("finance: invalid money %v", value))
	}
	return typography.Money(value, currency)
}

// tile 是一块圆角方格，中间放一枚染了色的图标。
func tile(glyph string, ink style.Color) ui.Element {
	return tintTile(glyph, func() style.Color { return ink })
}

// tintTile is tile for a tint that follows the state, as an overdue bill turns
// from red to its category color once paid.
func tintTile(glyph string, ink func() style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))
	box.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink().Alpha(0.12) }, ui.Snappy).Get), style.TextColor(ink))
	return box.Children(func() { ui.Icon(icon.Must(glyph)).Style(style.Width(18), style.Height(18)) })
}

// symbolTile shows a symbol's first letters in its palette tint.
func symbolTile(symbol string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := palette(t, len(symbol)+int(symbol[0]))
	r := []rune(symbol)
	return ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.14))).
		Children(func() {
			ui.Text(string(r[:min(2, len(r))])).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.TextColor(ink), style.NoShrink(true))
		})
}

// changeInk 涨用绿、跌用红，其余走哑色。
func changeInk(t *ui.Theme, change float64) style.Color {
	switch {
	case change > 0:
		return t.Success
	case change < 0:
		return t.Danger
	}
	return t.TextMuted
}

// changePill 是一枚带符号的百分比，配一支趋势箭头。
func changePill(change float64) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := changeInk(t, change)
	glyph := "minus"
	switch {
	case change > 0:
		glyph = "trending-up"
	case change < 0:
		glyph = "trending-down"
	}
	pill := ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(0.5), t.Space(2)), style.Radius(999))
	pill.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink.Alpha(0.12) }, ui.Snappy).Get)).Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get))
	return pill.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(12), style.Height(12)).ContentTransition(ui.ContentTransition{})
		kit.Numeric(fmt.Sprintf("%+.2f%%", change)).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true)).
			ContentTransition(ui.ContentTransition{Numeric: true})
	})
}

// palette 取主题里的第 i 个类别色。
func palette(t *ui.Theme, i int) style.Color {
	inks := [...]style.Color{t.Accent, t.Success, t.Warning, t.Danger, t.Accent.Mix(t.Success, 0.5), t.Warning.Mix(t.Danger, 0.5)}
	return inks[(i%len(inks)+len(inks))%len(inks)]
}

// inversePair 给一对反相的底色与文字，各自单独取默认值。
func inversePair(t *ui.Theme) (style.Color, style.Color) {
	fill, text := t.Inverse, t.InverseText
	if fill == style.Transparent {
		fill = t.Text
	}
	if text == style.Transparent {
		text = t.Background
	}
	return fill, text
}

// fact 是一小块带标签的数值方格。
func fact(label, value string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(0.5)), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).
		Children(func() {
			kit.Muted(label).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.SingleLine(true))
			kit.Numeric(value).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.85)), style.Width(style.Fill), style.SingleLine(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
}

// split 是一根堆叠条，下面配一份金额图例。
func split(values []float64, names []string, currency string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	total := 0.0
	for _, v := range values {
		total += v
	}
	if total <= 0 || !finite(total) {
		panic("finance: split needs a positive finite total")
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
		bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)))
		// 条子从左长出来是一次性入场：相位由绘制自算（kit.Ramp），长满就不再索要帧。
		grow := kit.Ramp(600*time.Millisecond, ui.EaseOut)
		bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			k := grow(p)
			x := r.X
			for i, v := range values {
				w := r.W * float32(v/total) * k
				if w > 0 {
					p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-t.Space(0.5)), H: r.H}, palette(t, i), 999)
				}
				x += w
			}
		}))
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Children(func() {
			for i, v := range values {
				ui.Row().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					ui.Box().Style(style.Width(t.Space(2)), style.Height(t.Space(2))).Style(style.NoShrink(true), style.Radius(999), style.Background(palette(t, i)))
					kit.Muted(names[i]).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
					money(v, currency).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.75)), style.Grow(1), style.MinWidth(0), style.TextAlign(style.End), style.SingleLine(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				}).Key(i)
			}
		})
	})
}
