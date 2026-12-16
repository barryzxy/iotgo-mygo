// Package dashboard 收的是分析与看板类的组件。
package dashboard

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Point 是序列里的一个值。
type Point struct {
	Label string
	Value float64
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

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func progress(value float64, color style.Color) ui.Element {
	c := ui.Current()
	if value < 0 || value > 1 || !finite(value) {
		panic("dashboard: progress must be in [0,1]")
	}
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Overflow(style.Clip), style.Background(style.Palette.SurfaceHover))
	share := float32(value)
	// 占比与颜色都由装配期的 value / color 一次定下，读数里一个信号也没有；
	// AnimateTo 建好就等于目标值（内核 doc：starts at target's value），套一层
	// 只每帧多造一个终值。要让条子真的跟着宿主动，得把 value 换成信号再重建补间。
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if share > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*share), H: r.H}, color, 999)
		}
	}))
	return bar
}

// series 在一片柔和的底色上画一条带动画的折线。
func series(who string, points []Point, ink style.Color) ui.Element {
	c := ui.Current()
	if len(points) < 2 {
		panic(fmt.Sprintf("dashboard: %s needs two points", who))
	}
	lo, hi := points[0].Value, points[0].Value
	for _, point := range points {
		if !finite(point.Value) {
			panic(fmt.Sprintf("dashboard: %s value at %q must be finite", who, point.Label))
		}
		lo, hi = min(lo, point.Value), max(hi, point.Value)
	}
	span := hi - lo
	if !finite(span) {
		panic(fmt.Sprintf("dashboard: %s range overflows", who))
	}
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(16)))
	// 入场按时间基推进：Draw 不再是每帧重跑，折线靠这条 ramp 长出来。
	draw := kit.Ramp(800*time.Millisecond, ui.EaseOut)
	// 每个点的高度由装配期那份 points 一次算出，读数里没有信号；真正在动的是上面
	// 那条 ramp，所以不再给恒定的目标套补间。
	ys := make([]float32, len(points))
	for i, point := range points {
		y := float32(0.5)
		if span > 0 {
			y = float32((point.Value - lo) / span)
		}
		ys[i] = y
	}
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		// 高度在 Draw 里算：那里才量得出真实宽高。
		pad := t.Space(1)
		at := func(i int) (float32, float32) {
			return r.X + pad + (r.W-2*pad)*float32(i)/float32(len(ys)-1), r.Y + pad + (r.H-2*pad)*(1-ys[i])
		}
		var line, area ui.Path
		x0, _ := at(0)
		xn, yn := at(len(ys) - 1)
		area.MoveTo(x0, r.Y+r.H)
		for i := range ys {
			x, y := at(i)
			if i == 0 {
				line.MoveTo(x, y)
			} else {
				line.LineTo(x, y)
			}
			area.LineTo(x, y)
		}
		area.LineTo(xn, r.Y+r.H).Close()
		d := draw(p)
		p.FillPath(&area, ink.Alpha(0.12*d))
		p.StrokePath(line.Trim(0, d), t.Space(0.5), ink)
		if d >= 1 {
			d := t.Space(2)
			p.Fill(ui.Rect{X: xn - d/2, Y: yn - d/2, W: d, H: d}, ink, 999)
		}
	}))
	return box
}

// statusInk colors a health state.
func statusInk(t *ui.Theme, s Status) style.Color {
	return [...]style.Color{t.Success, t.Warning, t.Danger}[s]
}

// statusGlyph 是一种健康状态对应的图标。
func statusGlyph(s Status) string {
	return [...]string{"circle-check", "triangle-alert", "circle-x"}[s]
}

// deltaChip tints a signed change by its leading sign.
func deltaChip(text string) ui.Element {
	ink, glyph := style.Palette.TextMuted, "minus"
	switch {
	case strings.HasPrefix(text, "+"):
		ink, glyph = style.Palette.Success, "trending-up"
	case falling(text):
		ink, glyph = style.Palette.Danger, "trending-down"
	}
	return tone(text, ink, glyph)
}

// tone 是一枚染色的胶囊，带一个图标和一个数字。
func tone(text string, ink style.Color, glyph string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	pill := ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(theme.InsetChip.Pad()), style.Radius(999))
	// ink 是调用方递进来的装配期量，读数里没信号，直接涂上去与套一层补间的终值同色。
	pill.Style(style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return pill.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(12), style.Height(12)).ContentTransition(ui.ContentTransition{})
		kit.Numeric(text).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
	})
}

// falling reports a change written with a minus sign.
func falling(text string) bool { return strings.HasPrefix(text, "-") || strings.HasPrefix(text, "−") }

// palette 取主题里第 i 个分类色。
func palette(t *ui.Theme, i int) style.Color {
	inks := [...]style.Color{t.Accent, t.Success, t.Warning, t.Danger, t.Accent.Mix(t.Success, 0.5), t.Warning.Mix(t.Danger, 0.5)}
	return inks[(i%len(inks)+len(inks))%len(inks)]
}

// number 按区域的千分位分组格式化一个整数或浮点数。
func number(v any) string {
	c := ui.Current()
	// 1.0 的 Region() 是 Reader：装配期取一次用 Peek，别在视图体里订阅。
	return i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), v, i18n.NumberOptions{Integer: true})
}

// moneyText writes an amount as typography.Money shows it.
func moneyText(v float64, currency string) string {
	c := ui.Current()
	return currency + " " + i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), v, i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2})
}

// tile 是一块染了底色的圆角方格，中间放一枚图标。
func tile(glyph string, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)) })
}

// unique panics unless names are set and distinct.
func unique(component string, names []string) {
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if n == "" || seen[n] {
			panic(fmt.Sprintf("dashboard: %s name %q must be unique and not empty", component, n))
		}
		seen[n] = true
	}
}

// card 是所有部件共用的那张卡面，只进场一次。
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}

// ptrValue 把宿主的 *T 镜像成一根信号：控件绑的是信号，宿主的字段跟着它回写，
// 所以点一下会重画视图，而不是停在装配时的样子。
//
// 桥是双向的：除了写回指针，还要把宿主从别处写的值读回来——1.0 的视图只装配一轮，
// 导出在后台完成、状态从存档里恢复这类改动不会重装这一格，少了轮询那一头，横幅与
// 勾选就一直停在装配那一刻。轮询与 input.ptrValue、form.ptrValue 同座桥，组件卸载
// 即停；`v != last` 保证自己刚写回的那次不会反过来顶掉用户正在点的值。
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("dashboard: nil " + what + " state")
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

// ptrBool 是开关版的 ptrValue。
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrString 是文字版的 ptrValue。
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrInt 是序号与计数版的 ptrValue。
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }
