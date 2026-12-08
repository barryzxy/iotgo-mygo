package game

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HandOptions word the cards; Label takes rank and suit.
type HandOptions struct {
	Label string
	Suits [4]string
}

// Hand fans cards; hover lifts; clicks pick one; cue Swipe.
func Hand(cards []Card, picked *int, o HandOptions) ui.Element {
	c := ui.Current()
	if picked == nil || len(cards) == 0 || len(cards) > 13 || *picked < -1 || *picked >= len(cards) {
		panic("game: Hand needs 1 to 13 cards and a pick in range")
	}
	names := make([]string, len(cards))
	for i, k := range cards {
		validCard("Hand", k)
		names[i] = fmt.Sprint(k.Rank, "/", k.Suit)
	}
	unique("Hand", names)
	def(&o.Label, "%s of %s")
	for i, name := range [...]string{"spades", "hearts", "diamonds", "clubs"} {
		def(&o.Suits[i], name)
	}
	t := ui.Untrack(c.Theme)
	w, h := t.Space(18), t.Space(26)
	n := len(cards)
	step := min(t.Space(10), w*0.6)
	mid := float64(n-1) / 2
	// Size the box to every rotated, dropped card.
	lo, hi, bottom := float32(math.Inf(1)), float32(math.Inf(-1)), float32(0)
	for i := range n {
		off := float64(i) - mid
		sin, cos := math.Sincos(off * 6 * math.Pi / 180)
		sin = math.Abs(sin)
		cx := float32(i)*step + w/2
		hw := float32(float64(w)/2*cos + float64(h)/2*sin)
		hh := float32(float64(w)/2*sin + float64(h)/2*cos)
		lo, hi = min(lo, cx-hw), max(hi, cx+hw)
		bottom = max(bottom, t.Space(8)+h/2+float32(off*off)*t.Space(0.6)+hh)
	}
	left := t.Space(2) - lo
	root := ui.Box().Style(s.Width(hi-lo+t.Space(4)), s.Height(bottom+t.Space(2))).Role(ui.RoleGroup)
	pick := ui.NewSignal(*picked)
	root.Children(func() {
		for i, k := range cards {
			off := float64(i) - mid
			angle := float32(off * 6)
			drop := float32(off*off) * t.Space(0.6)
			on := func() bool { return pick.Get() == i }
			b := ui.ButtonBase().Label(fmt.Sprintf(o.Label, k.Rank, o.Suits[k.Suit])).Style(s.Position(s.Absolute), s.Left(left+float32(i)*step), s.Top(t.Space(8)), s.Radius(t.Radius)).Style(s.Width(w), s.Height(h)).Checked(on).Key(names[i])
			bHot := kit.
				Hover(b)

			lift := ui.AnimateTo(func() float32 { return max(unit(bHot.Get())*0.6, unit(on())) }, ui.Snappy)
			// The deal runs once, when the hand is made.
			deal := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: 300 * time.Millisecond, Value: 0, Ease: ui.EaseOut}},
				ui.KeyframeOptions{Delay: time.Duration(i) * 50 * time.Millisecond})
			// One transform: Arrive would overwrite the lift.
			b.Style(s.Dynamic(func() s.Attr {
				return s.Translate(0, drop-lift.Get()*t.Space(7)+deal.Get()*t.Space(10))
			}))
			b.Style(s.Rotate(func() float32 { return angle*(1-lift.Get()*0.7) - float32(off)*12*deal.Get() }))
			b.Style(s.Opacity(func() float32 { return 1 - deal.Get() }))
			b.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			b.Style(s.Dynamic(func() s.Attr {
				return s.Shadow(s.BoxShadow{X: 0, Y: 1 + 3*lift.Get(), Blur: 3 + 6*lift.Get(), Spread: 0, Color: s.Palette.Text.Alpha(0.08 + 0.06*lift.Get())})
			}))
			b.Children(func() { face(k, w) })
			b.OnClick(func() {
				// 按牌面（不是建卡时的下标）找现在的位子：按下之后牌可能被重新发过。
				at := slices.IndexFunc(cards, func(x Card) bool { return x == k })
				if at < 0 {
					return
				}
				if on() {
					*picked = -1
				} else {
					*picked = at
				}
				pick.Set(*picked)
				sound.Play(sound.Swipe)
				kit.Log("Hand", "picked", "index", *picked)
			})
		}
	})
	return root
}
