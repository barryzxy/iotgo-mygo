package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Branch is a branch and its distance from its base.
type Branch struct {
	Name          string
	Ahead, Behind int
}

// BranchPickerOptions are the copy knobs of BranchPicker.
type BranchPickerOptions struct {
	Placeholder, Empty, Current string
}

// BranchPicker lists branches to search and pick; cue Select.
func BranchPicker(label string, branches []Branch, current *int, query *string, o BranchPickerOptions) (root, field ui.Element) {
	c := ui.Current()
	if label == "" || len(branches) == 0 || current == nil || query == nil || *current < 0 || *current >= len(branches) {
		panic(fmt.Sprintf("code: BranchPicker %q needs branches and bound values", label))
	}
	seen := map[string]bool{}
	for _, b := range branches {
		if b.Name == "" || seen[b.Name] || b.Ahead < 0 || b.Behind < 0 {
			panic(fmt.Sprintf("code: BranchPicker %q needs unique names and counts not below zero", label))
		}
		seen[b.Name] = true
	}
	def(&o.Placeholder, "Search branches")
	def(&o.Empty, "No branches match")
	def(&o.Current, "current")
	t := c.Theme()
	root = kit.Card().FillWidth().Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			field = input.SearchField(query, input.SearchFieldOptions{Placeholder: o.Placeholder}).Grow(1)
		})
		if field.Changed() {
			root.SetChanged()
		}
		q := strings.TrimSpace(*query)
		hits := 0
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleList).Children(func() {
			for i, b := range branches {
				lo, hi := kit.IndexFold(b.Name, q)
				if q != "" && lo < 0 {
					continue
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(b.Name)
				on := i == *current
				// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(b.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				kit.Stagger(root, row, hits)
				hits++
				row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on)), ui.Snappy))
				row.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ink := s.Palette.TextMuted
						if on {
							ink = s.Palette.Accent
						}
						ui.Icon(icon.Must("git-branch")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true), s.TextColor(ink))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Spans(kit.Marked(t, b.Name, lo, hi)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if b.Ahead > 0 {
							kit.Numeric("↑" + strconv.Itoa(b.Ahead)).FontSize(t.Rem(0.7)).TextColor(s.Palette.Success).Shrink(0)
						}
						if b.Behind > 0 {
							kit.Numeric("↓" + strconv.Itoa(b.Behind)).FontSize(t.Rem(0.7)).TextColor(s.Palette.Warning).Shrink(0)
						}
						if on {
							kit.Chip(o.Current, s.Palette.Accent)
						}
					})
				})
				if row.Clicked() && !on {
					*current = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("BranchPicker", "selected", "index", i)
				}
			}
			if hits == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4))).Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("search-x")).Size(20, 20).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty).FontSize(t.Rem(0.85))
				})
			}
		})
	})
	return root, field
}
