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

// SlotMachineOptions word the machine; Rand returns 0 to n-1.
type SlotMachineOptions struct {
	Spin, Win string
	Rand      func(n int) int
}

// SlotMachine spins three reels; each stop plays Tick.
func SlotMachine(symbols []string, reels *[3]int, o SlotMachineOptions) ui.Element {
	c := ui.Current()
	def(&o.Spin, "Spin")
	n := len(symbols)
	if reels == nil || n < 3 || n > 10 {
		panic(fmt.Sprintf("game: SlotMachine %q needs 3 to 10 symbols and reels", o.Spin))
	}
	unique("SlotMachine", symbols)
	for i, r := range reels {
		if r < 0 || r >= n {
			panic(fmt.Sprintf("game: SlotMachine %q reel %d shows %d of %d symbols", o.Spin, i, r, n))
		}
	}
	def(&o.Win, "Three of a kind!")
	if o.Rand == nil {
		o.Rand = pick
	}
	t := c.Theme()
	cell := t.Space(16)
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	spins := ui.Local(root, "spins", func() int { return 0 })
	from := ui.Local(root, "from", func() [3]int { return *reels })
	stopped := ui.Local(root, "stopped", func() int { return 3 })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(t.Text.Mix(t.Background, 0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		frame := ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius*1.5), s.Background(t.Text.Mix(t.Background, 0.12)))
		frame.Children(func() {
			for i := range 3 {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key([2]int{i, *spins})
				reel(symbols, (*from)[i], reels[i], *spins > 0, i, cell, stopped)
			}
		})
		win := *stopped == 3 && reels[0] == reels[1] && reels[1] == reels[2]
		if win {
			c.Key("win")
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Chip(o.Win, s.Palette.Success), s.Transform{Scale: 0.6}, 0)
		}
		busy := *stopped < 3
		c.Key("spin")
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Spin).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)).Disabled(busy))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(b.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText)
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("cherry", 16)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Spin).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if b.Clicked() && !busy {
			*from = *reels
			for i := range reels {
				r := o.Rand(n)
				if r < 0 || r >= n {
					panic(fmt.Sprintf("game: SlotMachine %q Rand gave %d for %d symbols", o.Spin, r, n))
				}
				reels[i] = r
			}
			*spins++
			*stopped = 0
			root.SetChanged()
			kit.Log("SlotMachine", "spun", "reels", *reels)
		}
	})
	return root
}

// reel rolls between symbols; its stop plays Tick.
func reel(symbols []string, from, to int, moving bool, i int, cell float32, stopped *int) {
	c := ui.Current()
	t := c.Theme()
	n := len(symbols)
	window := ui.Box().Size(cell, cell*1.25).Style(s.NoShrink(true), s.Overflow(s.Clip), s.Radius(t.Radius), s.Background(s.Palette.Background))
	pos := 0.0
	if moving {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		u := float64(window.Keyframes("roll", []ui.Keyframe{{Value: 0}, {At: time.Duration(900+350*i) * time.Millisecond, Value: 1}}))
		travel := float64((2+i)*n + (to-from+n)%n)
		pos = travel * (1 - math.Pow(1-u, 3))
		if u >= 1 && *stopped == i {
			*stopped = i + 1
			sound.Play(sound.Tick)
		}
	}
	whole := int(pos)
	frac := float32(pos - float64(whole))
	top := (from + whole) % n
	if !moving {
		top, frac = to, 0
	}
	window.Children(func() {
		for k := range 2 {
			// TODO(mygo 1.0): .Top(cell*0.125 + (float32(k)-frac)*cell) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(cell*0.125+(float32(k)-frac)*cell), s.Align(s.Center), s.Justify(s.Center)).Size(cell, cell).Children(func() {
				glyph(symbols[(top+k)%n], cell*0.55).Style(s.TextColor(s.Palette.Text))
			})
		}
	})
}
