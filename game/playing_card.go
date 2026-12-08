package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PlayingCardOptions word the card; Label takes rank and suit.
type PlayingCardOptions struct {
	Label, Down string
	Suits       [4]string
}

// PlayingCard flips over on a click; cue Swipe.
func PlayingCard(k Card, up *bool, o PlayingCardOptions) ui.Element {
	c := ui.Current()
	if up == nil {
		panic(fmt.Sprintf("game: PlayingCard %q needs a side", k.Rank))
	}
	validCard("PlayingCard", k)
	def(&o.Label, "%s of %s")
	def(&o.Down, "Face-down card")
	for i, name := range [...]string{"spades", "hearts", "diamonds", "clubs"} {
		def(&o.Suits[i], name)
	}
	t := ui.Untrack(c.Theme)
	w, h := t.Space(28), t.Space(40)
	// 显示的那一面住进信号：牌面跟着它重建。
	shown := ui.NewSignal(*up)
	// 想翻到的那一面另算：无障碍名立刻跟上，牌面等侧到最薄才换。
	want := ui.NewSignal(*up)
	// 两头都是满宽，重播一次也不会跳；组件建好就停在全宽上，首帧不演。
	flipFrames := []ui.Keyframe{{Value: 1}, {At: 210 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
		{At: 420 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}
	flip := ui.NewAnimated(1, ui.Snappy)
	label := func() string {
		if want.Get() {
			return fmt.Sprintf(o.Label, k.Rank, o.Suits[k.Suit])
		}
		return o.Down
	}
	b := ui.ButtonBase().Label(label).Style(s.Width(w), s.Height(h)).Style(s.Radius(t.Radius * 1.2)).Checked(want.Get)
	bHot := kit.
		Hover(b)
	lift := ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Snappy)
	// 侧到最窄的那一刻才换面：Watch 对着「想要的那一面」，连点也只会按最后一次换，
	// 两个定时器都读 want.Peek()，后到的那个说了算。
	ui.Watch(want.Get, func(next, _ bool) {
		if c.Preferences().ReduceMotion {
			shown.Set(next)
			return
		}
		c.After(210*time.Millisecond, func() { shown.Set(want.Peek()) })
	})
	b.Style(s.ScaleX(func() float32 { return max(0.03, flip.Get()) }), s.ScaleY(1))
	b.Style(s.Y(func() float32 { return -t.Space(1.5) * lift.Get() }))
	b.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	b.Style(s.Shadow(func() s.BoxShadow {
		return s.BoxShadow{X: 0, Y: 1 + 3*lift.Get(), Blur: 3 + 6*lift.Get(), Spread: 0, Color: s.Palette.Text.Alpha(0.08 + 0.06*lift.Get())}
	}))
	b.Children(func() {
		ui.DynamicOn(shown.Get, func(live bool) {
			if live {
				face(k, w)
			} else {
				back()
			}
		})
	})
	b.OnClick(func() {
		*up = !*up
		flip.Play(flipFrames)
		want.Set(*up)
		b.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("PlayingCard", "flipped", "up", *up)
	})
	return b
}
