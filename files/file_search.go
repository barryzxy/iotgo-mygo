package files

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileSearchOptions word the search.
type FileSearchOptions struct {
	Placeholder, Empty, All string
}

// FileSearch filters files by name and type; cue Select.
func FileSearch(label string, list []FileItem, query, kind *string, selected *int, o FileSearchOptions) ui.Element {
	c := ui.Current()
	validFiles("FileSearch", label, list)
	unique("FileSearch", label, list)
	if query == nil || kind == nil || selected == nil || *selected < -1 || *selected >= len(list) {
		panic(fmt.Sprintf("files: FileSearch %q needs bound search values", label))
	}
	def(&o.Placeholder, "Search files")
	def(&o.Empty, "No files match")
	def(&o.All, "All")
	t := c.Theme()
	counts := map[string]int{}
	var kinds []string
	for _, f := range list {
		ext := strings.ToLower(filepath.Ext(f.Name))
		if ext == "" {
			continue
		}
		if counts[ext] == 0 {
			kinds = append(kinds, ext)
		}
		counts[ext]++
	}
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			input.SearchField(query, input.SearchFieldOptions{Placeholder: o.Placeholder}).Style(s.Width(s.Fill)).OnChange(func() {
				root.SetChanged()
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Children(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for _, k := range append([]string{""}, kinds...) {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key("kind" + k)
					name, n := k, counts[k]
					if k == "" {
						name, n = o.All, len(list)
					}
					on := *kind == k
					// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					chip := kit.Press(ui.ButtonBase().Label(name).Style(s.Padding(t.Space(0.75), t.Space(2.5)), s.Radius(999)).Checked(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					chip.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Surface.Mix(t.SurfaceHover, unit(chip.Hovered())).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					chip.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on)) }, ui.Snappy).Get))
					chip.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(strconv.Itoa(n)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true)).Style(ui.LiveOpacity(0.7))
						})
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					chip.OnClick(func() {
						if !on {
							*kind = k
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("FileSearch", "filter", "kind", k)
						}
					})
				}
			})
		})
		q := strings.TrimSpace(*query)
		hits := 0
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleList).Children(func() {
			for i, f := range list {
				if *kind != "" && !strings.EqualFold(filepath.Ext(f.Name), *kind) {
					continue
				}
				lo, hi := kit.IndexFold(f.Name, q)
				if q != "" && lo < 0 {
					continue
				}
				c.Key(fileKey(f))
				on := i == *selected
				// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				kit.Stagger(root, row, hits)
				hits++
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on))
				}, ui.Snappy).Get))
				row.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						fileTile(f, t.Space(7))
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Spans(kit.Marked(t, f.Name, lo, hi)).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
							if f.Path != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(f.Path).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.SingleLine(true))
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						sizeText(f.Size).Style(s.FontSize(t.Rem(0.75)))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				row.OnClick(func() {
					if !on {
						*selected = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("FileSearch", "selected", "index", i)
					}
				})
			}
			if hits == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4))).Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("search-x")).Style(s.Width(20), s.Height(20)).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				})
			}
		})
	})
	return root
}
