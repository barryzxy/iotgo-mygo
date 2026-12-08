package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DiceOptions word the roller; Rand returns 0 to n-1.
type DiceOptions struct {
	Roll, Total string
	Rand        func(n int) int
}

// pips place each face's dots on a 3×3 grid.
var pips = [7][][2]int{{}, {{1, 1}}, {{0, 0}, {2, 2}}, {{0, 0}, {1, 1}, {2, 2}}, {{0, 0}, {2, 0}, {0, 2}, {2, 2}},
	{{0, 0}, {2, 0}, {1, 1}, {0, 2}, {2, 2}}, {{0, 0}, {2, 0}, {0, 1}, {2, 1}, {0, 2}, {2, 2}}}

// Dice rolls one to six dice that tumble; cue Drop.
func Dice(faces *[]int, o DiceOptions) ui.Element {
	c := ui.Current()
	def(&o.Roll, "Roll")
	if faces == nil || len(*faces) == 0 || len(*faces) > 6 {
		panic(fmt.Sprintf("game: Dice %q needs one to six dice", o.Roll))
	}
	for i, f := range *faces {
		if f < 1 || f > 6 {
			panic(fmt.Sprintf("game: Dice %q die %d shows %d, not 1 to 6", o.Roll, i, f))
		}
	}
	def(&o.Total, "Total %d")
	if o.Rand == nil {
		o.Rand = pick
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	gen := ui.NewSignal(0)
	root.Children(func() {
		ui.DynamicOn(gen.Get, func(roll int) {
			total := 0
			for _, f := range *faces {
				total += f
			}
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(3)), s.Justify(s.Center)).Children(func() {
				for i, f := range *faces {
					// 每次掷新键一次，骰子重新落地。
					die(f, time.Duration(i)*80*time.Millisecond).Key([2]int{i, roll})
				}
			})
			kit.Numeric(fmt.Sprintf(o.Total, total)).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
		b := kit.Press(ui.ButtonBase().Label(o.Roll).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("dices", 16)
				ui.Text(o.Roll).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			for i := range *faces {
				n := o.Rand(6)
				if n < 0 || n > 5 {
					panic(fmt.Sprintf("game: Dice %q Rand gave %d for 6 faces", o.Roll, n))
				}
				(*faces)[i] = n + 1
			}
			gen.Set(gen.Peek() + 1)
			sound.Play(sound.Drop)
			kit.Log("Dice", "rolled", "dice", len(*faces))
		})
	})
	return root
}

// die is one face that tumbles in after delay.
func die(f int, delay time.Duration) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	size := t.Space(15)
	d := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Radius(t.Radius*1.4), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.Palette.
		Text.Alpha(0.08)})).Label(fmt.Sprint(f))
	k := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: 650 * time.Millisecond, Value: 0, Ease: ui.EaseOut}}, ui.KeyframeOptions{Delay: delay})
	d.Style(s.Dynamic(func() s.Attr { return s.Translate(0, -t.Space(6)*k.Get()) }))
	d.Style(s.Rotate(func() float32 { return -540 * k.Get() })).Style(s.ScaleX(func() float32 { return 1 + 0.15*k.Get() }), s.ScaleY(func() float32 { return 1 + 0.15*k.Get() }))
	d.Draw(func(p *ui.Painter, r ui.Rect) {
		cell := r.W / 4
		for _, at := range pips[f] {
			x, y := r.X+cell*float32(at[0]+1), r.Y+cell*float32(at[1]+1)
			p.FillPath(ring(x, y, cell*0.32), s.Palette.Text)
		}
	})
	return d
}
