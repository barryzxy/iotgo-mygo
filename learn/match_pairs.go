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
	t := c.Theme()
	rowH, gap := t.Space(11), t.Space(2)
	place := make([]int, n)
	for j, i := range order {
		place[i] = j
	}
	done := 0
	for _, m := range *matched {
		if m {
			done++
		}
	}
	root := card().Role(ui.RoleGroup)
	// Picks are held by text, so a reorder keeps them.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	held := ui.Local(root, "sel", func() [2]string { return [2]string{} })
	missed := ui.Local(root, "miss", func() [2]string { return [2]string{} })
	find := func(k int, text string) int {
		for i, p := range pairs {
			if text != "" && [2]string{p.Left, p.Right}[k] == text {
				return i
			}
		}
		return -1
	}
	sel := [2]int{find(0, held[0]), find(1, held[1])}
	miss := [2]int{find(0, missed[0]), find(1, missed[1])}
	missAt := ui.Local(root, "at", func() time.Time { return time.Time{} })
	now := c.Now()
	flash := now.Sub(*missAt) < 450*time.Millisecond
	if flash {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(450*time.Millisecond - now.Sub(*missAt))
	}
	for k := range sel {
		if sel[k] < 0 || (*matched)[sel[k]] {
			sel[k], held[k] = -1, ""
		}
	}
	// pick toggles side k to pair i, then judges both.
	pick := func(k, i int) {
		if sel[k] == i {
			sel[k], held[k] = -1, ""
		} else {
			sel[k], held[k] = i, [2]string{pairs[i].Left, pairs[i].Right}[k]
		}
		if o.Picks != nil && *o.Picks < math.MaxInt {
			*o.Picks++
			root.SetChanged()
		}
		if sel[0] < 0 || sel[1] < 0 {
			sound.Play(sound.Tap)
			kit.Log("MatchPairs", "picked", "side", k, "pair", sel[k])
			return
		}
		right := sel[0] == sel[1]
		if right {
			(*matched)[sel[0]] = true
			root.SetChanged()
			sound.Play(sound.Success)
		} else {
			*missed, *missAt = *held, now
			sound.Play(sound.Error)
		}
		kit.Log("MatchPairs", "linked", "left", sel[0], "right", place[sel[1]], "match", right)
		*held = [2]string{}
	}
	root.Children(func() {
		kit.CardHead("link", o.Title, func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(done == n)
			if done == n {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success), s.Transform{Scale: 0.7}, 0)
			} else {
				kit.Chip(fmt.Sprintf(o.Count, done, n), s.Palette.Accent)
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(3))).Children(func() {
			item := func(label string, on, good, bad bool, k int) ui.Element {
				ink := s.Palette.Accent
				switch {
				case good:
					ink = s.Palette.Success
				case bad:
					ink = s.Palette.Danger
				}
				lit := on || good || bad
				// TODO(mygo 1.0): .Height(rowH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Height(rowH), s.Padding(0, t.Space(3)), s.Radius(t.Radius)).Disabled(good))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.12), unit(lit))
				}, ui.Snappy).Get))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, unit(lit)) }, ui.Snappy).Get))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				return kit.Arrive(b, s.Transform{Y: t.Space(1.5)}, time.Duration(k)*50*time.Millisecond).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(ink, 0.5*unit(lit))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(label).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.TextColor(t.Text.Mix(ink, 0.5*unit(lit))))
				})
			}
			// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(gap)).Children(func() {
				for i, p := range pairs {
					c.Key(strconv.Quote(p.Left))
					b := item(p.Left, sel[0] == i, (*matched)[i], flash && miss[0] == i, i)
					b.OnClick(func() {
						if !(*matched)[i] {
							pick(0, i)
						}
					})
				}
			})
			// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(float32(n)*rowH + float32(n-1)*gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			canvas := ui.Box().Style(s.Width(t.Space(14)), s.NoShrink(true), s.Height(float32(n)*rowH+float32(n-1)*gap))
			lines := make([]float32, n)
			for i, m := range *matched {
				if m {
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					lines[i] = canvas.Keyframes(pairs[i], []ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				}
			}
			canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				for i, k := range lines {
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
			// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(gap)).Children(func() {
				for j, i := range order {
					c.Key(strconv.Quote(pairs[i].Right))
					b := item(pairs[i].Right, sel[1] == i, (*matched)[i], flash && miss[1] == i, j)
					b.OnClick(func() {
						if !(*matched)[i] {
							pick(1, i)
						}
					})
				}
			})
		})
	})
	return root
}
