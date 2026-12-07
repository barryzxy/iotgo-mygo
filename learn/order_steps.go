package learn

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrderStepsOptions word the list; Count takes placed and total.
type OrderStepsOptions struct{ Title, Count, Done string }

// OrderSteps drags steps into order; cue Drop.
func OrderSteps(steps *[]string, correct []string, o OrderStepsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Put the steps in order")
	if steps == nil || len(correct) < 2 || len(*steps) != len(correct) {
		panic(fmt.Sprintf("learn: OrderSteps %q needs at least 2 steps, as many as the answer", o.Title))
	}
	unique("OrderSteps", correct)
	if !slices.Equal(slices.Sorted(slices.Values(*steps)), slices.Sorted(slices.Values(correct))) {
		panic(fmt.Sprintf("learn: OrderSteps %q steps are not the answer's steps", o.Title))
	}
	def(&o.Count, "%d of %d in place")
	def(&o.Done, "In order")
	t := c.Theme()
	placed := 0
	for i, s := range *steps {
		if s == correct[i] {
			placed++
		}
	}
	all := placed == len(correct)
	root := card().Role(ui.RoleList)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	id := ui.Local(root, "id", func() *int { return new(int) })
	from, to := -1, -1
	root.Children(func() {
		kit.CardHead("list-ordered", o.Title, func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(all)
			if all {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Done, style.Palette.Success), style.Transform{Scale: 0.7}, 0)
			} else {
				kit.Chip(fmt.Sprintf(o.Count, placed, len(correct)), style.Palette.Accent)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(3)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, s := range *steps {
				good := s == correct[i]
				c.Key(strconv.Quote(s))
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Cursor(style.CursorGrab), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})).Label(s).Focusable().Drag(stepDrag{list: *id, from: i})

				// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
				_, over := ui.DragOver[stepDrag](row)
				ink := style.Palette.Border
				if good {
					ink = style.Palette.Success
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())).Mix(style.Palette.Accent.Alpha(0.12), unit(over)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				row.Border(1, row.AnimateColor("line", ink.Mix(t.Accent, unit(over)), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					glyph("grip-vertical", 16).Style(style.TextColor(style.Palette.TextMuted))
					badge := ui.Box().Size(t.Space(6), t.Space(6)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					badge.Background(badge.AnimateColor("bg", t.SurfaceHover.Mix(t.Success, unit(good)), ui.Snappy))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					badge.TextColor(badge.AnimateColor("ink", t.TextMuted.Mix(t.AccentText, unit(good)), ui.Snappy))
					badge.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(fmt.Sprint(i+1)).Style(style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.NoShrink(true))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(s).Style(style.FontSize(t.Rem(0.84)), style.Grow(1), style.MinWidth(0))
				})
				// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
				if d, ok := ui.Drop[stepDrag](row); ok && d.list == *id && d.from != i {
					from, to = d.from, i
				}
			}
		})
	})
	if from >= 0 {
		s := (*steps)[from]
		*steps = slices.Insert(slices.Delete(slices.Clone(*steps), from, from+1), to, s)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("OrderSteps", "moved", "from", from, "to", to)
	}
	return root
}

type stepDrag struct {
	list *int
	from int
}
