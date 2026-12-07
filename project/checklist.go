package project

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChecklistItem is one editable checklist item; ID is unique.
type ChecklistItem struct {
	ID, Title string
	Done      bool
}

// ChecklistOptions word the card; Toggle formats each box's label.
type ChecklistOptions struct{ Title, Count, Add, NewItem, Toggle, Empty string }

// Checklist edits a checklist; cue Toggle, Pop.
func Checklist(items *[]ChecklistItem, o ChecklistOptions) ui.Element {
	c := ui.Current()
	if items == nil {
		panic("project: Checklist needs items")
	}
	def(&o.Title, "Checklist")
	def(&o.Count, "%d of %d")
	def(&o.Add, "Add item")
	def(&o.NewItem, "New item")
	def(&o.Toggle, "Toggle %s")
	def(&o.Empty, "No items yet")
	done := 0
	ids := make([]string, len(*items))
	for i, item := range *items {
		if item.Title == "" {
			panic(fmt.Sprintf("project: Checklist %q item %q is empty", o.Title, item.ID))
		}
		ids[i] = item.ID
		if item.Done {
			done++
		}
	}
	unique("Checklist", ids)
	t := c.Theme()
	share, ink := 0.0, s.Palette.Accent
	if len(*items) > 0 {
		share = float64(done) / float64(len(*items))
	}
	if len(*items) > 0 && done == len(*items) {
		ink = s.Palette.Success
	}
	root := card()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	made := ui.Local(root, "made", func() int { return 0 })
	root.Children(func() {
		kit.CardHead("list-checks", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Count, done, len(*items)), ink)
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(2.5), t.Space(2)))
		list.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(s.Fill), s.Padding(0, t.Space(1), t.Space(1.5), t.Space(1))).Children(func() { progress(share, ink) })
			if len(*items) == 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(1.5), t.Space(1)))
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("rows")
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rows := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
			rows.Children(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for i, item := range *items {
					c.Key(item.ID)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1)), s.Radius(t.Radius))
					last := ui.Local(row, "last", func() string { return item.Title })
					kit.Stagger(rows, row, i).Children(func() {
						// TODO(mygo 1.0): .Radius(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						box := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Toggle, item.Title)).Size(t.Space(5), t.Space(5)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1.25))).Checked(item.Done))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						box.Background(box.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(box.Hovered())).Mix(t.Success, unit(item.Done)), ui.Snappy))
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						box.Border(1, box.AnimateColor("line", t.Border.Mix(t.Success, unit(item.Done)), ui.Snappy))
						box.Children(func() {
							if item.Done {
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.AccentText)), s.Transform{Scale: 0.4}, 0)
							}
						})
						// TODO(mygo 1.0): this handler changes (*items)[i].Done, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						box.OnClick(func() {
							(*items)[i].Done = !(*items)[i].Done
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Checklist", "toggled", "index", i, "done", (*items)[i].Done)
						})
						// TODO(mygo 1.0): ui.EditableText takes a signal in 1.0, not a pointer: keep (*items)[i].Title in a *ui.Signal and pass it
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						edit := ui.EditableText(&(*items)[i].Title).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						edit.TextColor(edit.AnimateColor("ink", t.Text.Mix(t.TextMuted, unit(item.Done)), ui.Snappy))
						if item.Done {
							// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
							edit.Strikethrough()
						}
						// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
						if edit.Changed() {
							if strings.TrimSpace((*items)[i].Title) == "" {
								(*items)[i].Title = *last
								kit.Log("Checklist", "empty rejected")
							} else {
								*last = (*items)[i].Title
								root.SetChanged()
								sound.Play(sound.Pop)
								kit.Log("Checklist", "edited", "index", i)
							}
						} else {
							*last = (*items)[i].Title
						}
					})
				}
			})
			c.Key("add")
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			add := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(1)), s.Radius(t.Radius)))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			add.Background(add.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(add.Hovered())), ui.Snappy))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			add.TextColor(add.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(add.Hovered())), ui.Snappy))
			add.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					glyph("plus", 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Add).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): this handler changes *made, *items, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			add.OnClick(func() {
				id := ""
				for id == "" || slices.Contains(ids, id) {
					*made++
					id = fmt.Sprint("new-", *made)
				}
				*items = append(*items, ChecklistItem{ID: id, Title: o.NewItem})
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("Checklist", "added", "count", len(*items))
			})
		})
	})
	return root
}
