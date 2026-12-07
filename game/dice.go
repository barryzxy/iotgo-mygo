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
	total := 0
	for i, f := range *faces {
		if f < 1 || f > 6 {
			panic(fmt.Sprintf("game: Dice %q die %d shows %d, not 1 to 6", o.Roll, i, f))
		}
		total += f
	}
	def(&o.Total, "Total %d")
	if o.Rand == nil {
		o.Rand = pick
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	rolls := ui.Local(root, "rolls", func() int { return 0 })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Wrap(true), s.Gap(t.Space(3)), s.Justify(s.Center)).Children(func() {
			for i, f := range *faces {
				// A new key per roll replays the tumble.
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key([2]int{i, *rolls})
				die(f, time.Duration(i)*80*time.Millisecond)
			}
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprintf(o.Total, total)).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.NoShrink(true)).
			ContentTransition(ui.ContentTransition{Numeric: true})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Roll).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(b.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("dices", 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Roll).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes (*faces)[i], *rolls, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			for i := range *faces {
				n := o.Rand(6)
				if n < 0 || n > 5 {
					panic(fmt.Sprintf("game: Dice %q Rand gave %d for 6 faces", o.Roll, n))
				}
				(*faces)[i] = n + 1
			}
			*rolls++
			root.SetChanged()
			sound.Play(sound.Drop)
			kit.Log("Dice", "rolled", "dice", len(*faces))
		})
	})
	return root
}

// die is one face that tumbles in after delay.
func die(f int, delay time.Duration) {
	c := ui.Current()
	t := c.Theme()
	size := t.Space(15)
	// TODO(mygo 1.0): .Shadow(s.Palette.Text.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	d := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Radius(t.Radius*1.4), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.Palette.
		Text.Alpha(0.08)})).Label(fmt.Sprint(f))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	k := d.Keyframes("tumble", []ui.Keyframe{{Value: 1}, {At: 650 * time.Millisecond, Value: 0, Ease: ui.EaseOut}},
		ui.KeyframeOptions{Delay: delay})
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	d.Style(s.Translate(0, -t.Space(6)*k)).Style(s.Rotate(-540*k)).Style(s.ScaleX(1+0.15*k), s.ScaleY(1+0.15*k))
	d.Draw(func(p *ui.Painter, r ui.Rect) {
		cell := r.W / 4
		for _, at := range pips[f] {
			x, y := r.X+cell*float32(at[0]+1), r.Y+cell*float32(at[1]+1)
			p.FillPath(ring(x, y, cell*0.32), s.Palette.Text)
		}
	})
}
