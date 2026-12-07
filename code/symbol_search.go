package code

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SymbolSearchOptions word the field, the empty state and the count.
type SymbolSearchOptions struct {
	Placeholder, Empty string
	// Count words the tally, "%d" taking shown then total.
	Count string
	// Line words a line, "%d" taking the number.
	Line string
}

// SymbolSearch filters symbols as typed, marking the match; cue Select.
func SymbolSearch(label string, symbols []Symbol, query *string, chosen *int, o SymbolSearchOptions) (root, field ui.Element) {
	c := ui.Current()
	if label == "" || len(symbols) == 0 || query == nil || chosen == nil || *chosen < -1 || *chosen >= len(symbols) {
		panic(fmt.Sprintf("code: SymbolSearch %q needs symbols, a query and a choice or -1", label))
	}
	for _, s := range symbols {
		if s.Kind >= symbolKindCount || s.Name == "" || s.Line < 1 {
			panic(fmt.Sprintf("code: SymbolSearch %q needs a kind, a name and a line in every symbol", label))
		}
	}
	def(&o.Placeholder, "Search symbols")
	def(&o.Empty, "No symbols match")
	def(&o.Count, "%d of %d")
	def(&o.Line, ":%d")
	t := c.Theme()
	root = kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			field = input.SearchField(query, input.SearchFieldOptions{Placeholder: o.Placeholder}).Style(style.Grow(1))
		})
		field.OnChange(func() {
			root.SetChanged()
		})
		q := strings.TrimSpace(*query)
		hits := 0
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleList).Children(func() {
			seen := map[string]int{}
			for i, s := range symbols {
				lo, hi := kit.IndexFold(s.Name, q)
				if q != "" && lo < 0 {
					continue
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(ident(seen, fmt.Sprintf("%d %q %d", s.Kind, s.Name, s.Line)))
				on := i == *chosen
				// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(t.Space(1.25), t.Space(2)), style.Radius(t.Radius)).Checked(on))
				kit.Stagger(root, b, hits)
				hits++
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return style.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(style.Palette.Accent.Alpha(0.12), unit(on))
				}, ui.Snappy).Get))
				b.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						kindBadge(s.Kind)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Spans(kit.Marked(t, s.Name, lo, hi)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf(o.Line, s.Line)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.NoShrink(true))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if !on {
						*chosen = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("SymbolSearch", "selected", "index", i)
					}
				})
			}
			if hits == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key("empty").Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(4))).Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("search-x")).Style(style.Width(20), style.Height(20)).Style(style.TextColor(style.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.85)))
				})
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(1.5), t.Space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Count, hits, len(symbols))).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root, field
}
