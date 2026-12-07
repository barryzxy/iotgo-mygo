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
			kit.Numeric(fmt.Sprintf(o.Moves, *moves)).FontSize(t.Rem(0.8)).Bold().Shrink(0).
				ContentTransition(ui.ContentTransition{Numeric: true})
		}
		// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		board := ui.Box().Size(side, side).Style(s.NoShrink(true), s.Radius(t.Radius), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
		board.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, v := range *tiles {
				if v == 0 {
					continue
				}
				r, col := i/n, i%n
				near := r == gap/n && (col-gap%n == 1 || gap%n-col == 1) || col == gap%n && (r-gap/n == 1 || gap/n-r == 1)
				c.Key(v)
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Tile, v)).Style(s.Position(s.Absolute), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Size(cell, cell))
				x := b.AnimateTo("x", float32(col)*(cell+space), ui.Snappy)
				y := b.AnimateTo("y", float32(r)*(cell+space), ui.Snappy)
				b.Left(x).Top(y)
				ink := s.Palette.Accent
				if done {
					ink = s.Palette.Success
				}
				b.Background(b.AnimateColor("bg", t.Background.Mix(ink.Alpha(0.12), unit(near || done)).Mix(t.SurfaceHover, unit(b.Hovered() && near)), ui.Snappy))
				b.Border(1, b.AnimateColor("line", t.Border.Mix(ink, unit(done)), ui.Snappy))
				b.Children(func() {
					kit.Numeric(fmt.Sprint(v)).FontSize(t.Rem(1.1)).Bold().TextColor(t.Text.Mix(ink, unit(done))).Shrink(0)
				})
				if b.Clicked() && near && !done {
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
