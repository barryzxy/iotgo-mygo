package code

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SymbolKind is what a symbol is.
type SymbolKind uint8

// Symbol kinds.
const (
	SymFunc SymbolKind = iota
	SymType
	SymVar
	SymConst
	symbolKindCount
)

// Symbol is one symbol of a file.
type Symbol struct {
	Kind SymbolKind
	Name string
	Line int
}

// OutlineOptions name the kind sections and word lines.
type OutlineOptions struct {
	Funcs, Types, Vars, Consts string
	// Line words a line, "%d" taking the number.
	Line string
}

// Outline lists a file's symbols in sections by kind.
func Outline(label string, symbols []Symbol, selected *int, o OutlineOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(symbols) == 0 || selected == nil || *selected < -1 || *selected >= len(symbols) {
		panic(fmt.Sprintf("code: Outline %q needs a label, symbols and a choice or -1", label))
	}
	var count [symbolKindCount]int
	for _, s := range symbols {
		if s.Kind >= symbolKindCount || s.Name == "" || s.Line < 1 {
			panic(fmt.Sprintf("code: Outline %q needs a kind, a name and a line", label))
		}
		count[s.Kind]++
	}
	def(&o.Funcs, "Functions")
	def(&o.Types, "Types")
	def(&o.Vars, "Variables")
	def(&o.Consts, "Constants")
	def(&o.Line, ":%d")
	names := [symbolKindCount]string{o.Funcs, o.Types, o.Vars, o.Consts}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		k := 0
		for _, kind := range []SymbolKind{SymType, SymFunc, SymVar, SymConst} {
			if count[kind] == 0 {
				continue
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(kind)
			ui.Column().Style(style.Width(style.Fill)).Children(func() { k = outlineSection(root, kind, names[kind], count[kind], symbols, selected, o.Line, k) })
		}
	})
}

// outlineSection builds a kind's rows; it returns the stagger.
func outlineSection(root ui.Element, kind SymbolKind, name string, n int, symbols []Symbol, selected *int, line string, k int) int {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2), t.Space(0.5), t.Space(2))).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(name).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(strconv.Itoa(n)).Style(style.FontSize(t.Rem(0.7)), style.TextColor(style.Palette.TextMuted))
	})
	seen := map[string]int{}
	for i, s := range symbols {
		if s.Kind != kind {
			continue
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(ident(seen, fmt.Sprintf("%q %d", s.Name, s.Line)))
		on := i == *selected
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(t.Space(1), t.Space(2)), style.Radius(t.Radius)).Checked(on))
		kit.Stagger(root, b, k)
		k++
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(style.Palette.Accent.Alpha(0.12), unit(on)), ui.Snappy))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				kindBadge(s.Kind)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				txt := ui.Text(s.Name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
				if on {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					txt.Bold()
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(line, s.Line)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if b.Clicked() && !on {
			*selected = i
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("Outline", "selected", "index", i)
		}
	}
	return k
}
