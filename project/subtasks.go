package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Subtask is one checklist item.
type Subtask struct {
	Title string
	Done  bool
}

// SubtasksOptions word the list; Count takes done and total.
type SubtasksOptions struct{ Title, Count string }

// Subtasks shows a checklist with done count bar; cue Toggle.
func Subtasks(items *[]Subtask, o SubtasksOptions) ui.Element {
	c := ui.Current()
	if items == nil || len(*items) == 0 {
		panic("project: Subtasks needs items")
	}
	names := make([]string, len(*items))
	done := 0
	for i, item := range *items {
		names[i] = item.Title
		if item.Done {
			done++
		}
	}
	unique("Subtasks", names)
	def(&o.Title, "Subtasks")
	def(&o.Count, "%d of %d")
	t := c.Theme()
	all := done == len(*items)
	root := card()
	root.Children(func() {
		kit.CardHead("list-checks", o.Title, func() {
			ink := s.Palette.TextMuted
			if all {
				ink = s.Palette.Success
			}
			kit.Chip(fmt.Sprintf(o.Count, done, len(*items)), ink)
		})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(3), t.Space(1), t.Space(3))).Children(func() {
			progress(float64(done)/float64(len(*items)), t.Accent.Mix(t.Success, unit(all)))
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, item := range *items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(item.Title)
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(item.Title).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(item.Done))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.7*unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						box := ui.Box().Size(t.Space(4.5), t.Space(4.5)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1)), s.TextColor(s.Palette.AccentText))
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						box.Border(1, box.AnimateColor("line", t.Border.Mix(t.Success, unit(item.Done)), ui.Snappy))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						box.Background(box.AnimateColor("fill", s.Palette.Success.Alpha(unit(item.Done)), ui.Snappy)).Children(func() {
							if item.Done {
								c.Key("check")
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0)
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(row.AnimateColor("ink", t.Text.Mix(t.TextMuted, unit(item.Done)), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						text := ui.Text(item.Title).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.TextColor(row.AnimateColor("ink", t.Text.Mix(t.TextMuted, unit(item.Done)), ui.Snappy)))
						if item.Done {
							// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
							text.Strikethrough()
						}
					})
				})
				// TODO(mygo 1.0): this handler changes (*items)[i].Done, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				row.OnClick(func() {
					(*items)[i].Done = !item.Done
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Subtasks", "toggled", "index", i, "done", !item.Done)
				})
			}
		})
	})
	return root
}
