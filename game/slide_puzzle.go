package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlidePuzzleOptions word the puzzle; Moves takes a count.
type SlidePuzzleOptions struct{ Moves, Solved, Tile string }

// SlidePuzzle slides tiles into the 0 gap; cues Tick, Success.
func SlidePuzzle(tiles *[]int, o SlidePuzzleOptions) ui.Element {
	c := ui.Current()
	def(&o.Moves, "%d moves")
	if tiles == nil {
		panic("game: SlidePuzzle needs tiles")
	}
	n := 0
	for n*n < len(*tiles) {
		n++
	}
	if n*n != len(*tiles) || n < 3 || n > 5 {
		panic(fmt.Sprintf("game: SlidePuzzle needs 9, 16 or 25 tiles, got %d", len(*tiles)))
	}
	seen := make([]bool, n*n)
	gap := -1
	for i, v := range *tiles {
		if v < 0 || v >= n*n || seen[v] {
			panic(fmt.Sprintf("game: SlidePuzzle tile %d is %d; tiles must be 0 to %d once each", i, v, n*n-1))
		}
		seen[v] = true
		if v == 0 {
			gap = i
		}
	}
	if !solvable(*tiles, n, gap) {
		panic("game: SlidePuzzle cannot be solved from this order")
	}
	def(&o.Solved, "Solved in %d moves")
	def(&o.Tile, "Tile %d")
	t := c.Theme()
	cell, space := t.Space(15), t.Space(1.5)
	side := float32(n)*cell + float32(n-1)*space
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	moves := ui.Local(root, "moves", func() int { return 0 })
	done := solved(*tiles)
	root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(done)
		if done && *moves > 0 {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Chip(fmt.Sprintf(o.Solved, *moves), s.Palette.Success), s.Transform{Scale: 0.7}, 0)
		} else {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Moves, *moves)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		}
		// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		board := ui.Box().Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true), s.Radius(t.Radius), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
		board.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, v := range *tiles {
				if v == 0 {
					continue
				}
				r, col := i/n, i%n
				near := r == gap/n && (col-gap%n == 1 || gap%n-col == 1) || col == gap%n && (r-gap/n == 1 || gap/n-r == 1)
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Tile, v)).Style(s.Position(s.Absolute), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Style(s.Width(cell), s.Height(cell))).Key(v)
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				x := b.AnimateTo("x", float32(col)*(cell+space), ui.Snappy)
				y := b.AnimateTo("y", float32(r)*(cell+space), ui.Snappy)
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				b.Style(s.Left(x)).Style(s.Top(y))
				ink := s.Palette.Accent
				if done {
					ink = s.Palette.Success
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(ink.Alpha(0.12), unit(near || done)).Mix(t.SurfaceHover, unit(b.Hovered() && near))
				}, ui.Snappy).Get))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, unit(done)) }, ui.Snappy).Get))
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(ink, unit(done))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(v)).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(ink, unit(done))), s.NoShrink(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if near && !done {
						(*tiles)[i], (*tiles)[gap] = 0, v
						*moves++
						root.SetChanged()
						if solved(*tiles) {
							sound.Play(sound.Success)
						} else {
							sound.Play(sound.Tick)
						}
						kit.Log("SlidePuzzle", "slid", "tile", v, "moves", *moves)
					}
				})
			}
		})
	})
	return root
}

// solved says tiles run in order, the gap last.
func solved(tiles []int) bool {
	for i, v := range tiles[:len(tiles)-1] {
		if v != i+1 {
			return false
		}
	}
	return true
}

// solvable checks tile parity against the gap's row.
func solvable(tiles []int, n, gap int) bool {
	inv := 0
	for i, a := range tiles {
		for _, b := range tiles[i+1:] {
			if a != 0 && b != 0 && a > b {
				inv++
			}
		}
	}
	if n%2 == 1 {
		return inv%2 == 0
	}
	fromBottom := n - gap/n
	return (inv+fromBottom)%2 == 1
}
