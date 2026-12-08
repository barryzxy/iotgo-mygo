package learn

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pair is a left item and its matching right item.
type Pair struct{ Left, Right string }

// MatchPairsOptions word the board; Picks, if set, counts clicks.
type MatchPairsOptions struct {
	Title, Count, Done string
	Picks              *int
}

// MatchPairs links left to right; lines draw; cue Success.
//
// 1.0 的视图装配一次：每对「已连上」是一个镜像宿主的信号，连线长度、
// 两列的配色和徽记都读它；选中的两侧与 450ms 的错配闪烁也是信号。
func MatchPairs(pairs []Pair, order []int, matched *[]bool, o MatchPairsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Match the pairs")
	n := len(pairs)
	if matched == nil || n < 2 || n > 8 || len(order) != n || len(*matched) != n || o.Picks != nil && *o.Picks < 0 {
		panic(fmt.Sprintf("learn: MatchPairs %q needs 2 to 8 pairs, an order and a matched flag each", o.Title))
	}
	lefts, rights := make([]string, n), make([]string, n)
	for i, p := range pairs {
		lefts[i], rights[i] = p.Left, p.Right
	}
	unique("MatchPairs", lefts)
	unique("MatchPairs", rights)
	sorted := slices.Sorted(slices.Values(order))
	for i, v := range sorted {
		if v != i {
			panic(fmt.Sprintf("learn: MatchPairs %q order %v is not a permutation", o.Title, order))
		}
	}
	def(&o.Count, "%d of %d matched")
	def(&o.Done, "All matched")
	t := ui.Untrack(c.Theme)
	rowH, gap := t.Space(11), t.Space(2)
	place := make([]int, n)
	for j, i := range order {
		place[i] = j
	}
	// 每个 flag 镜像宿主的那一格：连线与徽记读信号，宿主仍拥有答案。
	flags := make([]*ui.Signal[bool], n)
	for i := range *matched {
		i := i
		flags[i] = ui.NewSignal((*matched)[i])
		ui.Watch(flags[i].Get, func(v, _ bool) { (*matched)[i] = v })
	}
	doneNow := func() int {
		done := 0
		for _, f := range flags {
			if f.Get() {
				done++
			}
		}
		return done
	}
	root := card().Role(ui.RoleGroup)
	// 选中按对号记，配对成功后由 flag 判定不再算数。
	held := ui.NewSignal([2]int{-1, -1})
	miss := ui.NewSignal([2]int{-1, -1})
	flash := ui.NewSignal(false)
	sel := func(k int) int {
		i := held.Get()[k]
		if i < 0 || flags[i].Get() {
			return -1
		}
		return i
	}
	// pick toggles side k to pair i, then judges both.
	pick := func(k, i int) {
		cur := held.Peek()
		if sel(k) == i {
			cur[k] = -1
		} else {
			cur[k] = i
		}
		held.Set(cur)
		if o.Picks != nil && *o.Picks < math.MaxInt {
			*o.Picks++
		}
		if cur[0] < 0 || cur[1] < 0 {
			sound.Play(sound.Tap)
			kit.Log("MatchPairs", "picked", "side", k, "pair", cur[k])
			return
		}
		right := cur[0] == cur[1]
		if right {
			flags[cur[0]].Set(true)
			sound.Play(sound.Success)
		} else {
			miss.Set(cur)
			flash.Set(true)
			c.After(450*time.Millisecond, func() { flash.Set(false) })
			sound.Play(sound.Error)
		}
		kit.Log("MatchPairs", "linked", "left", cur[0], "right", place[cur[1]], "match", right)
		held.Set([2]int{-1, -1})
	}
	root.Children(func() {
		kit.CardHead("link", o.Title, func() {
			ui.Show(func() bool { return doneNow() == n }, func() {
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success), s.Transform{Scale: 0.7}, 0)
			}, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Count, doneNow(), n) }, s.Palette.Accent)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(3))).Children(func() {
			item := func(label string, on, good, bad func() bool, k int) ui.Element {
				ink := func() s.Color {
					switch {
					case good():
						return t.Success
					case bad():
						return t.Danger
					}
					return t.Accent
				}
				lit := func() bool { return on() || good() || bad() }
				b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Height(rowH), s.Padding(0, t.Space(3)), s.Radius(t.Radius)).Disabled(good))
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(ink().Alpha(0.12), unit(lit()))
				}, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink(), unit(lit())) }, ui.Snappy).Get))
				return kit.Arrive(b, s.Transform{Y: t.Space(1.5)}, time.Duration(k)*50*time.Millisecond).Children(func() {
					ui.Text(label).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.TextColor(func() s.Color { return t.Text.Mix(ink(), 0.5*unit(lit())) }))
				})
			}
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(gap)).Children(func() {
				for i, p := range pairs {
					i := i
					b := item(p.Left, func() bool { return sel(0) == i }, func() bool { return flags[i].Get() }, func() bool { return flash.Get() && miss.Get()[0] == i }, i)
					b.OnClick(func() {
						if !flags[i].Peek() {
							pick(0, i)
						}
					}).Key(strconv.Quote(p.Left))

				}
			})
			canvas := ui.Box().Style(s.Width(t.Space(14)), s.NoShrink(true), s.Height(float32(n)*rowH+float32(n-1)*gap))
			lines := make([]*ui.Animated, n)
			for i := range pairs {
				i := i
				lines[i] = ui.AnimateTo(func() float32 {
					if flags[i].Get() {
						return 1
					}
					return 0
				}, ui.Snappy)
			}
			canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				for i, line := range lines {
					k := line.Get()
					if k <= 0 {
						continue
					}
					y0 := r.Y + float32(i)*(rowH+gap) + rowH/2
					y1 := r.Y + float32(place[i])*(rowH+gap) + rowH/2
					var link ui.Path
					link.MoveTo(r.X, y0).CubeTo(r.X+r.W/2, y0, r.X+r.W/2, y1, r.X+r.W, y1)
					p.StrokePath(link.Trim(0, k), t.Space(0.5), s.Palette.Success)
				}
			}))
			// 连线是画出来的、不是样式，画布不会自己跟：线一动就请它重画一帧。
			ui.Effect(func() {
				for _, line := range lines {
					line.Get()
				}
				canvas.Repaint()
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(gap)).Children(func() {
				for j, i := range order {
					j, i := j, i
					b := item(pairs[i].Right, func() bool { return sel(1) == i }, func() bool { return flags[i].Get() }, func() bool { return flash.Get() && miss.Get()[1] == i }, j)
					b.OnClick(func() {
						if !flags[i].Peek() {
							pick(1, i)
						}
					}).Key(strconv.Quote(pairs[i].Right))

				}
			})
		})
	})
	return root
}
