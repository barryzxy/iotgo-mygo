package game

import (
	"fmt"
	"slices"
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
	t := ui.Untrack(c.Theme)
	// 棋盘住进信号：落子只重建那一格，胜负线跟着最后一步画出来。
	boardNow := ui.NewSignal(*board)
	inks := [3]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Danger}
	cell, gap := t.Space(18), t.Space(2)
	side := 3*cell + 2*gap
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5), t.Space(4)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		ui.DynamicOn(boardNow.Get, func(g [9]Mark) {
			text, tone := fmt.Sprintf(o.Turn, o.Marks[turn(g)-1]), inks[turn(g)]
			switch won, _ := winner(&g); {
			case won != Blank:
				text, tone = fmt.Sprintf(o.Win, o.Marks[won-1]), inks[won]
			case !slices.Contains(g[:], Blank):
				text, tone = o.Draw, s.Palette.TextMuted
			}
			kit.Arrive(ui.Text(text).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.TextColor(tone), s.NoShrink(true)), s.Transform{Y: t.Space(1)}, 0)
		})
		ui.Box().Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true)).Children(func() {
			for i := range 9 {
				r, col := i/3, i%3
				x, y := float32(col)*(cell+gap), float32(r)*(cell+gap)
				ui.DynamicOn(func() Mark { return boardNow.Get()[i] }, func(m Mark) {
					// Taken cells are not buttons, so stay undimmed.
					if m != Blank {
						ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Radius(t.Radius), s.Background(s.Palette.SurfaceHover.Alpha(0.6))).Style(s.Width(cell), s.Height(cell)).
							Label(fmt.Sprintf(o.Taken, i+1, o.Marks[m-1])).Children(func() { markBox(m, inks[m], cell) })
						return
					}
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Cell, i+1)).Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Radius(t.Radius)).Style(s.Width(cell), s.Height(cell)).
						Disabled(func() bool { g := boardNow.Get(); won, _ := winner(&g); return won != Blank }))
					bHot := kit.
						Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Alpha(0.6).Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
					b.OnClick(func() {
						cur := boardNow.Peek()
						if won, _ := winner(&cur); won != Blank {
							return
						}
						cur[i] = turn(cur)
						*board = cur
						boardNow.Set(cur)
						if won, _ := winner(&cur); won != Blank {
							sound.Play(sound.Success)
						} else {
							sound.Play(sound.Pop)
						}
						kit.Log("TicTacToe", "moved", "cell", i, "mark", cur[i])
					})
				})
			}
			ui.DynamicOn(boardNow.Get, func(g [9]Mark) {
				won, line := winner(&g)
				if won == Blank {
					return
				}
				over := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0)).Style(s.Width(side), s.Height(side))
				draw := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				// 画布只取快照：线一笔笔拉出来，靠每帧重画。
				ui.Effect(func() { draw.Get(); over.Repaint() })
				a, z := lines[line][0], lines[line][2]
				center := func(i int) (float32, float32) {
					return float32(i%3)*(cell+gap) + cell/2, float32(i/3)*(cell+gap) + cell/2
				}
				over.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
					x0, y0 := center(a)
					x1, y1 := center(z)
					var path ui.Path
					path.MoveTo(r.X+x0, r.Y+y0).LineTo(r.X+x1, r.Y+y1)
					p.StrokePath(path.Trim(0, draw.Peek()), t.Space(1.25), inks[won].Alpha(0.85))
				}))
			})
		})
		b := kit.Press(ui.ButtonBase().Label(o.Reset).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Text(o.Reset).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		b.OnClick(func() {
			*board = [9]Mark{}
			boardNow.Set([9]Mark{})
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
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(s.Width(size), s.Height(size))
	draw := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	// 画面只在绘制时读进度，靠这个效应每帧要一次重画。
	ui.Effect(func() { draw.Get(); box.Repaint() })
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		in := r.W * 0.28
		w := t.Space(1.25)
		u := draw.Peek()
		if m == MarkO {
			p.StrokePath(ring(r.X+r.W/2, r.Y+r.H/2, r.W/2-in).Trim(0, u), w, ink)
			return
		}
		var a, b ui.Path
		a.MoveTo(r.X+in, r.Y+in).LineTo(r.X+r.W-in, r.Y+r.H-in)
		b.MoveTo(r.X+r.W-in, r.Y+in).LineTo(r.X+in, r.Y+r.H-in)
		p.StrokePath(a.Trim(0, min(1, u*2)), w, ink)
		p.StrokePath(b.Trim(0, max(0, u*2-1)), w, ink)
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

// turn is the mark about to move: X opens, so X moves on level counts.
func turn(board [9]Mark) Mark {
	xs, os := 0, 0
	for _, m := range board {
		switch m {
		case MarkX:
			xs++
		case MarkO:
			os++
		}
	}
	if xs > os {
		return MarkO
	}
	return MarkX
}
