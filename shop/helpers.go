// Package shop 放店铺组件。
package shop

import (
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Product 是一件可售的商品。
type Product struct {
	Name, Brand string
	Price       float64
	// OldPrice 是打折前的原价，没打折时为 0。
	OldPrice float64
	Stock    int
	Image    *ui.Bitmap
	// Rating 是这些 Reviews 打分的均值，无人打分时为 0。
	Rating  float64
	Reviews int
}

// CartItem 是一件商品和它的数量。
type CartItem struct {
	Product  Product
	Quantity int
}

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

// ptrValue 把宿主的 *T 镜像成一支双向信号，绑上去的控件才能保持反应：
// ui.Watch 把信号写回指针，每 tick 的轮询把宿主在别处的写送进信号。
// 守卫让自己刚写回的那一笔不反过来顶掉宿主的在途值，卸载后轮询收手。
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("shop: nil " + what + " state")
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

// ptrSlice 镜像宿主的 *[]T：切片不可比较，信号按 slices.Equal 建，
// 两头都要克隆，宿主原位 append 时信号才看得见这是一个新的值。
func ptrSlice[T comparable](ptr *[]T, what string) *ui.Signal[[]T] {
	if ptr == nil {
		panic("shop: nil " + what + " state")
	}
	sig := ui.NewSignalFunc(slices.Clone(*ptr), slices.Equal[[]T])
	last, alive := slices.Clone(*ptr), true
	ui.OnCleanup(func() { alive = false })
	ui.WatchFunc(sig.Get, func(v, _ []T) { *ptr, last = slices.Clone(v), slices.Clone(v) }, slices.Equal[[]T])
	kit.EveryTick(func() {
		if !alive {
			return
		}
		if v := slices.Clone(*ptr); !slices.Equal(v, last) {
			last = v
			sig.Set(v)
		}
	})
	return sig
}

// ptrBool 把宿主的 *bool 镜像成一支信号，如 ptrValue 对任意类型做的那样。
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrInt 把宿主的 *int 镜像成一支信号。
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// ptrString 把宿主的 *string 镜像成一支信号。
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrFloat64 把宿主的 *float64 镜像成一支信号。
func ptrFloat64(ptr *float64) *ui.Signal[float64] { return ptrValue(ptr, "float64") }

// ptrBoolSlice 把宿主的 *[]bool 镜像成一支信号，如 ptrSlice 做的那样。
func ptrBoolSlice(ptr *[]bool) *ui.Signal[[]bool] { return ptrSlice(ptr, "[]bool") }

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validProduct(component string, p Product) {
	if p.Name == "" || p.Price < 0 || p.OldPrice != 0 && p.OldPrice < p.Price || !finite(p.Price) || !finite(p.OldPrice) || p.Stock < 0 ||
		!(p.Rating >= 0 && p.Rating <= 5) || p.Reviews < 0 || p.Rating > 0 && p.Reviews == 0 {
		panic(fmt.Sprintf("shop: %s product %q needs prices, stock and a rating in [0,5] with reviews", component, p.Name))
	}
}

// stars 画五颗星，其中 rating 颗填成暖色。
func stars(rating float64, side float32) ui.Element {
	if !(rating >= 0 && rating <= 5) {
		panic(fmt.Sprintf("shop: stars need a rating in [0,5], got %v", rating))
	}

	gap := side * 0.15
	box := ui.Box().Style(style.Width(5*side+4*gap), style.Height(side)).Style(style.NoShrink(true))
	fill := ui.AnimateTo(func() float32 { return float32(rating) }, ui.Smooth)
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		row := func(ink style.Color) {
			for i := range 5 {
				var path ui.Path
				starPath(&path, r.X+float32(i)*(side+gap)+side/2, r.Y+side/2, side/2)
				p.FillPath(&path, ink)
			}
		}
		row(style.Palette.Border)
		cur := fill.Get()
		whole := float32(int(cur))
		w := whole*(side+gap) + (cur-whole)*side
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, 0, func() { row(style.Palette.Warning) })
	}))
}

// starPath traces a five-point star around (x, y).
func starPath(p *ui.Path, x, y, radius float32) {
	for i := range 10 {
		rr := radius
		if i%2 == 1 {
			rr = radius * 0.45
		}
		a := float64(i)*math.Pi/5 - math.Pi/2
		px, py := x+rr*float32(math.Cos(a)), y+rr*float32(math.Sin(a))
		if i == 0 {
			p.MoveTo(px, py)
		} else {
			p.LineTo(px, py)
		}
	}
	p.Close()
}

// stepper 是一枚「减号、数量、加号」药丸，绑在一支数量信号上；提示音由调用方放。
// 1.0 的组件只跑一次，数量必须住信号里，禁用态与数字才跟着点击滚动。
func stepper(qty *ui.Signal[int], maxQty func() int, less, more string) (dec, inc ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		side := func(name, glyph string, off func() bool) ui.Element {
			b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(7)), style.Height(t.Space(7))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999))).Disabled(off)
			// 悬停底色走 s.Hover：交互态是属性，不再每帧轮询 Hovered()。
			b.Style(style.Hover(style.Background(style.Palette.SurfaceHover)), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
			return b.Children(func() {
				ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx))
			})
		}
		dec = side(less, "minus", func() bool { return qty.Get() <= 1 })
		label := ui.NewMemoFunc(func() string { return fmt.Sprint(qty.Get()) }, func(a, b string) bool { return a == b })
		kit.Numeric(label.Get).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.MinWidth(t.Space(5)), style.TextAlign(style.Center)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		inc = side(more, "plus", func() bool { return qty.Get() >= maxQty() })
		dec.OnClick(func() {
			if v := qty.Peek(); v > 1 {
				qty.Set(v - 1)
			}
		})
		inc.OnClick(func() {
			if v := qty.Peek(); v < maxQty() {
				qty.Set(v + 1)
			}
		})
	})
	return dec, inc
}

func money(value float64, currency string) ui.Element {
	if currency == "" || value < 0 || !finite(value) {
		panic("shop: money needs a currency and nonnegative value")
	}
	return typography.Money(value, currency)
}

// moneyLive is money() for an amount that moves with the view: it binds a memo
// so the figure re-tallies when its inputs change, as typography.Money takes a
// ui.FloatValue (memo, signal or func), not just a plain float64.
func moneyLive(value *ui.Memo[float64], currency string) ui.Element {
	if currency == "" {
		panic("shop: money needs a currency")
	}
	return typography.Money(value, currency)
}

func signedMoney(value float64, currency string) ui.Element {
	if currency == "" || !finite(value) {
		panic("shop: money needs a currency and finite value")
	}
	return typography.Money(value, currency)
}

func moneyText(value float64, currency string) string {
	c := ui.Current()
	if currency == "" || value < 0 || !finite(value) {
		panic("shop: money needs a currency and nonnegative value")
	}
	o := i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2}
	// 区域只决定这一串数字怎么排版，装配期问一次就够，取它走 Peek。
	return currency + " " + i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), value, o)
}

// addButton is an accent pill for "add"-style actions; hover darkens it via
// s.Hover instead of the old per-frame Hovered() poll.
func addButton(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius), style.TextColor(style.Palette.AccentText)))
	return b.Style(style.Background(style.Palette.Accent), style.Hover(style.Background(t.AccentHover)), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
}

// radio 是一个圆圈，点亮时圆点弹进来。
func radio(on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ring := ui.Box().Style(style.Width(t.Space(4.5)), style.Height(t.Space(4.5))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999))
	ring.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	ring.Style(style.Dynamic(func() style.Attr {
		return style.BorderColor(t.Border.Mix(t.Accent, unit(on())))
	}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	return ring.Children(func() {
		dot := ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.Radius(999), style.Background(style.Palette.Accent))
		k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
		dot.Style(style.ScaleX(func() float32 { return max(0, k.Get()) }), style.ScaleY(func() float32 { return max(0, k.Get()) }))
	})
}

// thumb 是一张方形的商品图，或者一块包裹占位。
func thumb(img *ui.Bitmap, side float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// img 是建件时传入的静态参数，这个分支只走一次，没有问题。
	if img == nil {
		return ui.Box().Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.TextColor(style.Palette.TextMuted)).
			Children(func() {
				ui.Icon(icon.Must("package")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
			})
	}
	return ui.Image(img).Fit(ui.Cover).Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Radius(t.Radius))
}

// checkbox 是一个方框，选中时填满并弹出对勾。
func checkbox(on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(t.Space(4.5)), style.Height(t.Space(4.5))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Space(1)), style.TextColor(style.Palette.AccentText))
	box.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	box.Style(style.Dynamic(func() style.Attr {
		return style.Of(
			style.Background(style.Palette.Accent.Alpha(unit(on()))),
			style.BorderColor(t.Border.Mix(t.Accent, unit(on()))),
		)
	}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
	return box.Children(func() {
		ui.Icon(icon.Must("check")).Style(style.Width(12), style.Height(12)).
			Style(style.ScaleX(func() float32 { return max(0, k.Get()) }), style.ScaleY(func() float32 { return max(0, k.Get()) }))
	})
}
