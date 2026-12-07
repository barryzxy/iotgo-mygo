package game

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Skill is one tree node; it needs all of Requires.
type Skill struct {
	ID, Name, Icon string
	Requires       []string
	Cost           int
}

// SkillTreeOptions word the tree; Learn takes a skill name.
type SkillTreeOptions struct{ Title, Points, Learn, Learned, Cost string }

// SkillTree unlocks skills along their links; cue Success.
func SkillTree(skills []Skill, learned *[]string, points *int, o SkillTreeOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Skills")
	if learned == nil || points == nil || len(skills) == 0 || *points < 0 {
		panic(fmt.Sprintf("game: SkillTree %q needs skills, learned IDs and points of at least 0", o.Title))
	}
	ids := make([]string, len(skills))
	index := map[string]int{}
	for i, s := range skills {
		if s.Name == "" || s.Icon == "" || s.Cost < 1 {
			panic(fmt.Sprintf("game: SkillTree %q needs a name, icon and a cost of at least 1", s.ID))
		}
		ids[i] = s.ID
		index[s.ID] = i
	}
	unique("SkillTree", ids)
	for _, s := range skills {
		for _, r := range s.Requires {
			if _, ok := index[r]; !ok || r == s.ID {
				panic(fmt.Sprintf("game: SkillTree %q requires unknown skill %q", s.ID, r))
			}
		}
	}
	for _, id := range *learned {
		if _, ok := index[id]; !ok {
			panic(fmt.Sprintf("game: SkillTree %q learned unknown skill %q", o.Title, id))
		}
	}
	def(&o.Points, "%d points")
	def(&o.Learn, "Learn %s")
	def(&o.Learned, "%s, learned")
	def(&o.Cost, "%d pt")
	depth := skillDepth(o.Title, skills, index)
	rows, slot := map[int]int{}, make([]int, len(skills))
	deepest := 0
	for i := range skills {
		slot[i] = rows[depth[i]]
		rows[depth[i]]++
		deepest = max(deepest, depth[i])
	}
	has := func(id string) bool { return slices.Contains(*learned, id) }
	open := func(s Skill) bool {
		for _, r := range s.Requires {
			if !has(r) {
				return false
			}
		}
		return !has(s.ID) && *points >= s.Cost
	}
	t := c.Theme()
	node, rowH := t.Space(13), t.Space(26)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("git-fork", o.Title, func() {
			tone := style.Palette.TextMuted
			if *points > 0 {
				tone = style.Palette.Warning
			}
			kit.Chip(fmt.Sprintf(o.Points, *points), tone)
		})
		view := ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill))
		seen := view.LayoutBounds().W
		kit.Settle(view, []float32{seen}, func() []float32 { return []float32{view.LayoutBounds().W} })
		widest := 0
		for _, n := range rows {
			widest = max(widest, n)
		}
		// Each node keeps room for its label; wide rows scroll.
		w := max(seen, float32(widest)*t.Space(30))
		at := func(i int) (float32, float32) {
			n := rows[depth[i]]
			return w * (float32(slot[i]) + 0.5) / float32(n), t.Space(4) + float32(depth[i])*rowH + node/2
		}
		view.Children(func() {
			// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(float32(deepest+1)*rowH + t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			canvas := ui.Box().Style(style.Width(w), style.Height(float32(deepest+1)*rowH+t.Space(4)))
			canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				for i, s := range skills {
					for _, req := range s.Requires {
						x0, y0 := at(index[req])
						x1, y1 := at(i)
						ink := style.Palette.Border
						if has(req) && has(s.ID) {
							ink = style.Palette.Accent
						} else if has(req) {
							ink = style.Palette.Accent.Alpha(0.4)
						}
						var link ui.Path
						// Links leave below the name and cost labels.
						y0, y1 = r.Y+y0+node/2+t.Space(8), r.Y+y1-node/2
						mid := (y0 + y1) / 2
						link.MoveTo(r.X+x0, y0).CubeTo(r.X+x0, mid, r.X+x1, mid, r.X+x1, y1)
						p.StrokePath(&link, t.Space(0.5), ink)
					}
				}
			}))
			canvas.Children(func() {
				for i, s := range skills {
					x, y := at(i)
					learnedNow, can := has(s.ID), open(s)
					label := fmt.Sprintf(o.Learn, s.Name)
					if learnedNow {
						label = fmt.Sprintf(o.Learned, s.Name)
					}
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(s.ID)
					// TODO(mygo 1.0): .Left(x - node/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Top(y - node/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(label).Style(style.Position(style.Absolute), style.Left(x-node/2), style.Top(y-node/2), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)).Size(node, node).
						Disabled(!can && !learnedNow))
					ink := style.Palette.TextMuted
					switch {
					case learnedNow:
						ink = style.Palette.Accent
					case can:
						ink = style.Palette.Warning
					}
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					b.Background(b.AnimateColor("bg", t.SurfaceHover.Mix(t.Accent, unit(learnedNow)).Mix(style.Palette.Warning.Alpha(0.15), unit(can)), ui.Snappy))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					b.Border(t.Space(0.5), b.AnimateColor("line", t.Border.Mix(ink, unit(learnedNow || can)), ui.Snappy))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(b, style.Transform{Scale: 0.6}, time.Duration(depth[i])*80*time.Millisecond).Children(func() {
						g := glyph(s.Icon, 20)
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						g.TextColor(g.AnimateColor("ink", t.TextMuted.Mix(t.AccentText, unit(learnedNow)).Mix(t.Warning, unit(can)), ui.Snappy))
					})
					// TODO(mygo 1.0): .Left(x - t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Top(y + node/2 + t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Position(style.Absolute), style.Left(x-t.Space(14)), style.Top(y+node/2+t.Space(1)), style.Width(t.Space(28)), style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, unit(!learnedNow && !can))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Name).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.TextColor(t.Text.Mix(t.TextMuted, unit(!learnedNow && !can))), style.Width(style.Fill), style.TextAlign(style.Center), style.SingleLine(true))
						if !learnedNow {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Cost, s.Cost)).Style(style.FontSize(t.Rem(0.6)), style.NoShrink(true))
						}
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && can {
						*learned = append(*learned, s.ID)
						*points -= s.Cost
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("SkillTree", "learned", "index", i, "left", *points)
					}
				}
			})
		})
	})
	return root
}

// skillDepth is each skill's row along requirements; loops panic.
func skillDepth(title string, skills []Skill, index map[string]int) []int {
	depth := make([]int, len(skills))
	state := make([]int, len(skills))
	var visit func(i int) int
	visit = func(i int) int {
		switch state[i] {
		case 1:
			panic(fmt.Sprintf("game: SkillTree %q requirements form a loop at %q", title, skills[i].ID))
		case 2:
			return depth[i]
		}
		state[i] = 1
		d := 0
		for _, r := range skills[i].Requires {
			d = max(d, visit(index[r])+1)
		}
		depth[i], state[i] = d, 2
		return d
	}
	for i := range skills {
		visit(i)
	}
	return depth
}
