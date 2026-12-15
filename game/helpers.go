// Package game 收的是做游戏界面的组件。
package game

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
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

// hostLive 把宿主的值镜像成一支信号，控件读的是这支信号，再靠 ui 时钟上的
// 轮询把宿主自己的写入搬回来。1.0 的视图只跑一次：一条只被告知首个数字的
// 进度条，在应用又写下新值之后仍会一直显示那个旧数。
//
// 与 overlay 里 hostInt 同一套：数据归宿主（应用）所有，件只负责把信号画出来。
// 值参数在视图造好之后就再没有人读，所以「会在外面变的数」（血量、连击、经验）
// 一律收指针，靠这条轮询把宿主的写入搬进信号。50 毫秒够肉眼无感，又不必每帧醒。
func hostLive[T comparable](get func() T) *ui.Signal[T] {
	c := ui.Current()
	sig := ui.NewSignal(get())
	var tick func()
	tick = func() {
		if v := get(); v != sig.Peek() {
			sig.Set(v)
		}
		c.After(50*time.Millisecond, tick)
	}
	c.After(0, tick)
	return sig
}

// 字形是一个 Lucide 图标大小的 DIP 正方形。
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card 是各件共用的那张卡片底面，自带入场。
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.
		Text.Alpha(0.06)}))
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// tile 是一块染上底色的图标方格。
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// meter 是一根条，按 share 的比例用墨色填进去。
func meter(share float32, ink style.Color) ui.Element {
	return liveMeter(func() float32 { return share }, ink)
}

// liveMeter is meter for a share the app keeps changing: the bar follows what
// share reads, so a hit drains it instead of leaving the width it was built
// with. The fill and the colour each keep their own animated value, made once
// here for that reason.
func liveMeter(share func() float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	// 三段动画都在组件级建一次：放到重绘分支里会从目标值重新起跳，
	// 每秒钟的推进就变成了硬跳。
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	to := ui.AnimateTo(func() float32 { return max(0, min(1, share())) }, ui.Smooth)
	col := ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy)
	// 画布从这几个动画值取色取宽，所以它们一动就要请一帧重画。
	ui.Effect(func() { grow.Get(); to.Get(); col.Get(); bar.Repaint() })
	return bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * to.Peek(), H: r.H}, col.Peek(), 999)
	}))
}

// 条目重复或为空白时，unique 直接 panic。
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("game: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// number 按当前区域设置给整数加分位分隔。
func number(n any) string {
	c := ui.Current()
	region := ui.Untrack(c.Region).Peek()
	return i18n.FormatNumber(region.FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// pick 是默认的随机取法，结果落在 [0, n)。
func pick(n int) int { return rand.IntN(n) }

// ellipse 是一条闭合的椭圆路径。
func ellipse(cx, cy, rx, ry float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-ry)
	p.CubeTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	p.CubeTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	p.CubeTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	p.CubeTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	return p.Close()
}

// ring 是一个圆路径，从正上方起笔顺时针绕。
func ring(cx, cy, r float32) *ui.Path { return ellipse(cx, cy, r, r) }

// heart 是一条实心心形路径，收在 r 里。
func heart(r ui.Rect) *ui.Path {
	var p ui.Path
	x, y, w, h := r.X, r.Y, r.W, r.H
	p.MoveTo(x+w/2, y+h*0.92)
	p.CubeTo(x+w*0.1, y+h*0.62, x-w*0.02, y+h*0.3, x+w*0.2, y+h*0.12)
	p.CubeTo(x+w*0.36, y, x+w*0.48, y+h*0.08, x+w/2, y+h*0.22)
	p.CubeTo(x+w*0.52, y+h*0.08, x+w*0.64, y, x+w*0.8, y+h*0.12)
	p.CubeTo(x+w*1.02, y+h*0.3, x+w*0.9, y+h*0.62, x+w/2, y+h*0.92)
	return p.Close()
}

// wedge 是一块扇形路径，弧度自正上方起顺时针计。
func wedge(cx, cy, r float32, a, b float64) *ui.Path {
	var p ui.Path
	p.MoveTo(cx, cy)
	steps := max(2, int(math.Ceil((b-a)/(math.Pi/24))))
	for i := 0; i <= steps; i++ {
		th := a + (b-a)*float64(i)/float64(steps)
		p.LineTo(cx+r*float32(math.Sin(th)), cy-r*float32(math.Cos(th)))
	}
	return p.Close()
}

// Rarity 给一件物品定稀有度。
type Rarity int

const (
	Common Rarity = iota
	Uncommon
	Rare
	Epic
	Legendary
)

func rarityInk(t *ui.Theme, r Rarity) style.Color {
	return [...]style.Color{t.TextMuted, t.Success, t.Accent, t.Accent.Mix(t.Danger, 0.5), t.Warning}[r]
}

func validRarity(component, label string, r Rarity) {
	if r < Common || r > Legendary {
		panic(fmt.Sprintf("game: %s %q rarity %d is not Common to Legendary", component, label, r))
	}
}

// Suit 是一张扑克牌的花色。
type Suit int

const (
	SuitSpades Suit = iota
	SuitHearts
	SuitDiamonds
	SuitClubs
)

// Card 是一张扑克牌；Rank 按牌角印出的写法，如 "Q"。
type Card struct {
	Rank string
	Suit Suit
}

func validCard(component string, k Card) {
	if strings.TrimSpace(k.Rank) == "" || k.Suit < SuitSpades || k.Suit > SuitClubs {
		panic(fmt.Sprintf("game: %s card %q needs a rank and a suit", component, k.Rank))
	}
}

func suitMark(s Suit) string { return [...]string{"spade", "heart", "diamond", "club"}[s] }

func suitInk(t *ui.Theme, s Suit) style.Color {
	if s == SuitHearts || s == SuitDiamonds {
		return t.Danger
	}
	return t.Text
}

// face 画牌面：角上的点数压在一枚大花色记号之上。
func face(k Card, w float32) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := suitInk(t, k.Suit)
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(w*0.06), style.Align(style.Start), style.TextColor(ink)).Children(func() {
		ui.Column().Style(style.Align(style.Center), style.Gap(0), style.NoShrink(true)).Children(func() {
			ui.Text(k.Rank).Style(style.FontSize(w*0.2), style.FontWeight(style.Bold), style.NoShrink(true))
			glyph(suitMark(k.Suit), w*0.14)
		})
		ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() { glyph(suitMark(k.Suit), w*0.38) })
	})
}

// back 是牌背那块带花纹的面。
func back() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(t.Space(1))).Children(func() {
		b := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(t.Radius*0.6), style.Background(style.Palette.Accent), style.Align(style.Center), style.Justify(style.Center))
		b.Draw(kit.Inside(t.Radius*0.6, func(p *ui.Painter, r ui.Rect) {
			step := t.Space(2)
			for y := r.Y + step/2; y < r.Y+r.H; y += step {
				for x := r.X + step/2; x < r.X+r.W; x += step {
					p.FillPath(ring(x, y, step*0.18), style.Palette.AccentText.Alpha(0.35))
				}
			}
		}))
		b.Children(func() { glyph("sparkles", 20).Style(style.TextColor(style.Palette.AccentText)) })
	})
}

// countdown 给出还剩的整秒数与到下一整秒的等待；取 0 表示时间已到，
// 没有下一次要等。
func countdown(until, now time.Time) (int64, time.Duration) {
	// Unix seconds: Sub saturates past 292 years.
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs <= 0 {
		return 0, 0
	}
	frac := time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
	if frac == 0 {
		frac = time.Second
	}
	return secs, frac + time.Millisecond
}

// clock 把秒数排成 m:ss，超过一小时则排成 h:mm:ss。
func clock(secs int64) string {
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

// star 是一条实心五角星路径，收在 r 里。
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// stars 画三颗星，其中 n 颗用墨色填上。
func stars(n int, size float32, ink style.Color) {
	ui.Row().Style(style.Gap(size * 0.15)).Children(func() {
		for i := range 3 {
			b := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
			on := i < n
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				if on {
					p.FillPath(star(r), ink)
				} else {
					p.FillPath(star(r), style.Palette.TextMuted.Alpha(0.25))
				}
			})
		}
	})
}
