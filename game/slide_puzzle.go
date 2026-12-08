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
	t := ui.Untrack(c.Theme)
	cell, space := t.Space(15), t.Space(1.5)
	side := float32(n)*cell + float32(n-1)*space
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	// 步数与棋盘代次住进信号：标题、每格的可滑性与颜色都跟着它们算。
	mv := ui.NewSignal(0)
	gen := ui.NewSignal(0)
	gapOf := func() int {
		gen.Get()
		for i, v := range *tiles {
			if v == 0 {
				return i
			}
		}
		return -1
	}
	done := func() bool {
		gen.Get()
		return solved(*tiles)
	}
	root.Children(func() {
		ui.DynamicOn(func() [2]int {
			fin := 0
			if done() {
				fin = 1
			}
			return [2]int{mv.Get(), fin}
		}, func(k [2]int) {
			if k[1] == 1 && k[0] > 0 {
				kit.Arrive(kit.Chip(fmt.Sprintf(o.Solved, k[0]), s.Palette.Success), s.Transform{Scale: 0.7}, 0)
			} else {
				kit.Numeric(fmt.Sprintf(o.Moves, k[0])).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			}
		})
		board := ui.Box().Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true), s.Radius(t.Radius), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
		board.Children(func() {
			for i, v := range *tiles {
				if v == 0 {
					continue
				}
				r, col := i/n, i%n
				// 数字自己的格位也住进信号：滑进空格后，下一次可滑与否按新格算。
				idx := ui.NewSignal(i)
				near := func() bool {
					at := idx.Get()
					g := gapOf()
					tr, tc := at/n, at%n
					gr, gc := g/n, g%n
					return tr == gr && (tc-gc == 1 || gc-tc == 1) || tc == gc && (tr-gr == 1 || gr-tr == 1)
				}
				ink := func() s.Color {
					if done() {
						return t.Success
					}
					return t.Accent
				}
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Tile, v)).Style(s.Position(s.Absolute), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Style(s.Width(cell), s.Height(cell))).Key(v)
				bHot := kit.
					Hover(b)

				// 每格自己走：滑进空格时只这一格从旧格移过去。
				x := ui.NewAnimated(float32(col)*(cell+space), ui.Snappy)
				y := ui.NewAnimated(float32(r)*(cell+space), ui.Snappy)
				b.Style(s.Left(x.Get)).Style(s.Top(y.Get))
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(ink().Alpha(0.12), unit(near() || done())).Mix(t.SurfaceHover, unit(bHot.Get() && near()))
				}, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink(), unit(done())) }, ui.Snappy).Get))
				b.Children(func() {
					kit.Numeric(fmt.Sprint(v)).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.TextColor(func() s.Color { return t.Text.Mix(ink(), unit(done())) }), s.NoShrink(true))
				})
				b.OnClick(func() {
					at := idx.Peek()
					if done() || !near() {
						return
					}
					g := gapOf()
					gr, gc := g/n, g%n
					x.Animate(float32(gc)*(cell+space), ui.Snappy)
					y.Animate(float32(gr)*(cell+space), ui.Snappy)
					(*tiles)[at], (*tiles)[g] = 0, v
					idx.Set(g)
					mv.Set(mv.Peek() + 1)
					gen.Set(gen.Peek() + 1)
					root.SetChanged()
					if done() {
						sound.Play(sound.Success)
					} else {
						sound.Play(sound.Tick)
					}
					kit.Log("SlidePuzzle", "slid", "tile", v, "moves", mv.Peek())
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
