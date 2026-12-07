package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mark is a tic-tac-toe cell.
type Mark int

const (
	Blank Mark = iota
	MarkX
	MarkO
)

// TicTacToeOptions word the game; Taken takes a cell and mark.
type TicTacToeOptions struct {
	Turn, Win, Draw, Reset, Cell, Taken string
	Marks                               [2]string
}

var lines = [8][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}

// TicTacToe draws its win line; cues Pop, Success.
func TicTacToe(board *[9]Mark, o TicTacToeOptions) ui.Element {
	c := ui.Current()
	if board == nil {
		panic("game: TicTacToe needs a board")
	}
	xs, os := 0, 0
	for i, m := range board {
		switch m {
		case MarkX:
			xs++
		case MarkO:
			os++
		case Blank:
		default:
			panic(fmt.Sprintf("game: TicTacToe cell %d holds %d", i, m))
		}
	}
	if xs != os && xs != os+1 {
		panic(fmt.Sprintf("game: TicTacToe has %d X and %d O; X moves first", xs, os))
	}
	def(&o.Turn, "%s to move")
	def(&o.Win, "%s wins")
	def(&o.Draw, "Draw")
	def(&o.Reset, "New game")
	def(&o.Cell, "Cell %d")
	def(&o.Taken, "Cell %d, %s")
	if o.Marks == [2]string{} {
		o.Marks = [2]string{"X", "O"}
	}
	t := c.Theme()
	won, line := winner(board)
	full := xs+os == 9
	next := MarkX
	if xs > os {
		next = MarkO
	}
	inks := [3]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Danger}
	cell, gap := t.Space(18), t.Space(2)
	side := 3*cell + 2*gap
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		text, tone := fmt.Sprintf(o.Turn, o.Marks[next-1]), inks[next]
		switch {
		case won != Blank:
			text, tone = fmt.Sprintf(o.Win, o.Marks[won-1]), inks[won]
		case full:
			text, tone = o.Draw, s.Palette.TextMuted
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(text)
		// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(ui.Text(text).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.TextColor(tone), s.NoShrink(true)), s.Transform{Y: t.Space(1)}, 0)
		ui.Box().Size(side, side).Style(s.NoShrink(true)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, m := range board {
				r, col := i/3, i%3
				x, y := float32(col)*(cell+gap), float32(r)*(cell+gap)
				// Taken cells are not buttons, so stay undimmed.
				if m != Blank {
					c.Key(takenCell(i))
					// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Radius(t.Radius), s.Background(s.Palette.SurfaceHover.Alpha(0.6))).Size(cell, cell).
						Label(fmt.Sprintf(o.Taken, i+1, o.Marks[m-1])).Children(func() { markBox(m, inks[m], cell) })
					continue
				}
				c.Key(i)
				// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Cell, i+1)).Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Radius(t.Radius)).Size(cell, cell).
					Disabled(won != Blank))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.6).Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && won == Blank {
					board[i] = next
					root.SetChanged()
					if w, _ := winner(board); w != Blank {
						sound.Play(sound.Success)
					} else {
						sound.Play(sound.Pop)
					}
					kit.Log("TicTacToe", "moved", "cell", i, "mark", next)
				}
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if won != Blank {
				// Cells take int keys; the line takes its own type.
				c.Key(winLine(line))
				over := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0)).Size(side, side)
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				draw := over.Keyframes("win", []ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				a, z := lines[line][0], lines[line][2]
				center := func(i int) (float32, float32) {
					return float32(i%3)*(cell+gap) + cell/2, float32(i/3)*(cell+gap) + cell/2
				}
				over.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					x0, y0 := center(a)
					x1, y1 := center(z)
					var path ui.Path
					path.MoveTo(r.X+x0, r.Y+y0).LineTo(r.X+x1, r.Y+y1)
					p.StrokePath(path.Trim(0, draw), t.Space(1.25), inks[won].Alpha(0.85))
				}))
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Reset).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
		b.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Reset).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		// TODO(mygo 1.0): this handler changes *board, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*board = [9]Mark{}
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("TicTacToe", "reset")
		})
	})
	return root
}

// markBox draws an X or O that draws in.
func markBox(m Mark, ink s.Color, size float32) {
	c := ui.Current()
	t := c.Theme()
	box := ui.Box().Size(size, size)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	draw := box.Keyframes("draw", []ui.Keyframe{{Value: 0}, {At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		in := r.W * 0.28
		w := t.Space(1.25)
		if m == MarkO {
			p.StrokePath(ring(r.X+r.W/2, r.Y+r.H/2, r.W/2-in).Trim(0, draw), w, ink)
			return
		}
		var a, b ui.Path
		a.MoveTo(r.X+in, r.Y+in).LineTo(r.X+r.W-in, r.Y+r.H-in)
		b.MoveTo(r.X+r.W-in, r.Y+in).LineTo(r.X+in, r.Y+r.H-in)
		p.StrokePath(a.Trim(0, min(1, draw*2)), w, ink)
		p.StrokePath(b.Trim(0, max(0, draw*2-1)), w, ink)
	})
}

// winner is the mark holding a line and that line.
func winner(board *[9]Mark) (Mark, int) {
	for i, l := range lines {
		if m := board[l[0]]; m != Blank && board[l[1]] == m && board[l[2]] == m {
			return m, i
		}
	}
	return Blank, -1
}

type winLine int

type takenCell int
