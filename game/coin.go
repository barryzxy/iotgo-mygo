package game

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoinOptions word the coin; Count takes side and tally.
type CoinOptions struct {
	Heads, Tails, Flip, Count string
	Rand                      func(n int) int
}

// Coin flips a coin edge over edge; cue Pop.
func Coin(heads *bool, o CoinOptions) ui.Element {
	c := ui.Current()
	def(&o.Flip, "Flip")
	if heads == nil {
		panic(fmt.Sprintf("game: Coin %q needs a side", o.Flip))
	}
	def(&o.Heads, "Heads")
	def(&o.Tails, "Tails")
	def(&o.Count, "%s %d")
	if o.Rand == nil {
		o.Rand = pick
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	face := ui.NewSignal(*heads)
	tally := ui.NewSignal([2]int{})
	flips := ui.NewSignal(0)
	// The spin goes 0 to 1 over one flip and settles at the landed face.
	spin := ui.NewAnimated(1, ui.Animation{})
	frames := []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}
	// Six half turns land on the result face. 只在重建分支里被调用，所以 Peek。
	up := func() bool {
		turn := float64(spin.Peek()) * 6 * math.Pi
		shown := face.Peek()
		if int(turn/math.Pi)%2 == 1 && spin.Peek() < 1 {
			shown = !shown
		}
		return shown
	}
	root.Children(func() {
		size := t.Space(24)
		coin := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
		coin.Style(s.ScaleX(func() float32 {
			return float32(math.Max(0.04, math.Abs(math.Cos(float64(spin.Get())*6*math.Pi))))
		}), s.ScaleY(1))
		coin.Style(s.Dynamic(func() s.Attr {
			return s.Translate(0, -t.Space(8)*float32(math.Sin(float64(spin.Get())*math.Pi)))
		}))
		coin.Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2
			p.FillPath(ring(cx, cy, rr), s.Palette.Warning)
			p.FillPath(ring(cx, cy, rr*0.84), t.Warning.Mix(t.Background, 0.25))
		})
		coin.Children(func() {
			// 面随硬币翻：翻转在播放，标记就跟着换。
			ui.DynamicOn(spin.Get, func(float32) {
				mark := "crown"
				if !up() {
					mark = "star"
				}
				glyph(mark, size*0.42).Style(s.TextColor(t.Warning.Mix(t.Text, 0.45)))
			})
		})
		ui.DynamicOn(flips.Get, func(int) {
			side := o.Tails
			if face.Peek() {
				side = o.Heads
			}
			ui.Text(side).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.NoShrink(true)).
				Style(s.Opacity(ui.AnimateTo(func() float32 { return unit(spin.Get() >= 1) }, ui.Smooth).Get))
			counts := tally.Peek()
			ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
				kit.Chip(fmt.Sprintf(o.Count, o.Heads, counts[0]), s.Palette.Warning)
				kit.Chip(fmt.Sprintf(o.Count, o.Tails, counts[1]), s.Palette.TextMuted)
			})
		})
		b := kit.Press(ui.ButtonBase().Label(o.Flip).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("coins", 16)
				ui.Text(o.Flip).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			n := o.Rand(2)
			if n < 0 || n > 1 {
				panic(fmt.Sprintf("game: Coin %q Rand gave %d for 2 sides", o.Flip, n))
			}
			spin.Play(frames)
			*heads = n == 0
			face.Set(*heads)
			counts := tally.Get()
			counts[n]++
			tally.Set(counts)
			flips.Set(flips.Get() + 1)
			sound.Play(sound.Pop)
			kit.Log("Coin", "flipped", "heads", *heads)
		})
	})
	return root
}
