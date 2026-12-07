// Package data holds tables, lists, trees and queries.
package data

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// columns checks a table's columns.
func columns(component, label string, cols []Column) {
	if label == "" || len(cols) == 0 {
		panic(fmt.Sprintf("data: %s %q needs columns", component, label))
	}
	for _, col := range cols {
		if col.Title == "" || col.Width < 0 || !finite(col.Width) {
			panic(fmt.Sprintf("data: %s %q columns need titles and finite widths", component, label))
		}
	}
}

// line lays a row of cells after lead.
func line(e ui.Element, cols []Column, lead func(), cell func(col int)) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return e.Style(style.Width(style.Fill)).Style(style.Gap(t.Space(3))).Style(style.Align(style.Center)).Style(style.Padding(theme.InsetRow.Pad())).Children(func() {
		if lead != nil {
			lead()
		}
		for i, col := range cols {
			box := ui.Row().Style(style.Align(style.Center)).Key(i)
			if col.Width > 0 {
				// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
				box.Style(style.Width(col.Width)).Style(style.Shrink(0))
			} else {
				// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
				box.Style(style.Grow(1))
			}
			if col.End {
				// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
				box.Style(style.Justify(style.End))
			}
			box.Children(func() { cell(i) })
		}
	})
}

// frame is a table's bordered box.
func frame(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Role(ui.RoleGroup).Label(label)
}

// hovered is a row tinting on hover or lit.
func hovered(lit bool) ui.Element {
	r := ui.Row()
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	bg := style.Palette.SurfaceHover.Alpha(unit(r.Hovered()))
	if lit {
		bg = style.Palette.Accent.Alpha(0.1)
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return r.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg }, ui.Snappy).Get))
}

// head shows column titles, sorting when sort is set.
func head(root ui.Element, component string, cols []Column, sort *ui.SortOrder, lead func()) {
	c := ui.Current()
	t := c.Theme()
	line(ui.Row().Style(style.Background(style.Palette.Surface)), cols, lead, func(i int) {
		title := cols[i].Title
		if sort == nil {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8)), style.SingleLine(true))
			return
		}
		on := sort.Column == title
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(title).Style(style.Gap(t.Space(1)), style.Align(style.Center), style.Radius(t.Radius)))
		b.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			arrow := ui.Icon(icon.Must("arrow-up")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			arrow.Style(style.Rotate(180 * arrow.AnimateTo("turn", unit(on && sort.Descending), ui.Snappy))).
				Style(ui.LiveOpacity(arrow.AnimateTo("show", 0.25+0.75*unit(on), ui.Snappy)))
		})
		// TODO(mygo 1.0): this handler changes *sort, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*sort = ui.SortOrder{Column: title, Descending: on && !sort.Descending}
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log(component, "sorted", "column", i, "descending", sort.Descending)
		})
	})
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// branch is a tree row: indent, arrow, content. decorate gets the row
// itself before its content is built, to mark it as a drag source or a
// drop target; nil leaves the row as it is.
func branch(root ui.Element, component, expand, path string, depth int, kids bool, open *ui.Selection[string],
	decorate func(ui.Element), content func()) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(0, t.Space(1), 0, t.Space(1)+t.Space(4)*float32(depth)))
	if decorate != nil {
		decorate(row)
	}
	row.Children(func() {
		if !kids {
			ui.Box().Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.NoShrink(true))
		} else {
			on := open.Has(path)
			b := kit.Press(ui.ButtonBase().Label(expand).Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))).Expanded(on)
			b.Children(func() { chevron(on) })
			b.OnClick(func() {
				toggle(open, path)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log(component, "toggled", "depth", depth, "open", !on)
			})
		}
		content()
	})
}

// kids springs open a branch's children.
func kids(open bool, children func()) {
	if open {
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		ui.Column().Key("kids").Style(style.Width(style.Fill), style.Overflow(style.Clip)).Transition(spring).Children(children)
	}
}

// named checks sibling names are distinct, without "/".
func named(component, label string, names []string) {
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || strings.Contains(n, "/") || seen[n] {
			panic(fmt.Sprintf("data: %s %q names need text, no /, and no twins", component, label))
		}
		seen[n] = true
	}
}

// chevron is an arrow turning open.
func chevron(open bool) {
	c := ui.Current()
	ch := ui.Icon(icon.Must("chevron-right")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
	turn := float32(90)
	if c.Direction() == ui.RightToLeft {
		turn = -90
	}
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	ch.Style(style.Rotate(turn * ch.AnimateTo("turn", unit(open), ui.Snappy)))
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
// spring bounces a row's height open and shut.
var spring = ui.ElementTransition{Animation: &ui.Bouncy, Enter: &ui.Motion{Collapse: true}, Exit: &ui.Motion{Collapse: true}}

// checkbox is a box whose mark pops in.
func checkbox(label string, on *bool, mixed bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.CheckboxBase(on).Label(label)
	if mixed {
		// TODO(mygo 1.0): Mixed is .AccessMixed(v); a check box of three states is ui.CheckboxState(sig, label) with ui.CheckMixed
		b.Mixed()
	}
	lit := *on || mixed
	b.Children(func() {
		mark := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius/2), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		mark.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Accent, unit(lit)) }, ui.Snappy).Get)).Children(func() {
			glyph := "check"
			if mixed {
				glyph = "minus"
			}
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			k := mark.AnimateTo("pop", unit(lit), ui.Bouncy)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Icon(icon.Must(glyph)).Style(style.Width(12), style.Height(12)).Style(style.TextColor(style.Palette.AccentText)).Style(style.ScaleX(k), style.ScaleY(k)).ContentTransition(ui.ContentTransition{})
		})
	})
	return b
}

// height is h, or the default for zero.
func height(h float32) float32 {
	c := ui.Current()
	if h < 0 || !finite(h) {
		panic("data: Height must be finite and not negative")
	}
	if h == 0 {
		return c.Theme().Space(80)
	}
	return h
}

// unique checks items are non-empty and distinct.
func unique(component, label string, items []string) {
	seen := map[string]bool{}
	for _, it := range items {
		if it == "" || seen[it] {
			panic(fmt.Sprintf("data: %s %q items need distinct text", component, label))
		}
		seen[it] = true
	}
}

// move puts rows before row to.
func move(items []string, rows []int, to int) []string {
	picked, rest, k := []string{}, []string{}, to
	for i, it := range items {
		if slices.Contains(rows, i) {
			picked = append(picked, it)
			if i < to {
				k--
			}
		} else {
			rest = append(rest, it)
		}
	}
	return slices.Concat(rest[:k], picked, rest[k:])
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// toggle flips k in s.
func toggle[K comparable](s *ui.Selection[K], k K) {
	if s.Has(k) {
		s.Remove(k)
	} else {
		s.Add(k)
	}
}

// def fills an empty copy field.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// valid reports whether i indexes n items.
func valid(i, n int) bool { return i >= 0 && i < n }

func finite(v float32) bool { return finite64(float64(v)) }

func finite64(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// scalar is a JSON scalar's text and color.
func scalar(t *ui.Theme, v any) (string, style.Color) {
	switch v := v.(type) {
	case string:
		return strconv.Quote(v), t.Success
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64), t.Accent
	case bool:
		return strconv.FormatBool(v), t.Warning
	case nil:
		return "null", t.TextMuted
	case map[string]any, []any:
		return "", t.TextMuted
	}
	panic(fmt.Sprintf("data: JSONTree cannot show %T", v))
}

// letters names column i: A, B, … AA.
func letters(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

// ruleCopy names a rule row's parts.
type ruleCopy struct{ field, op, value, remove string }

// ruleRow edits one rule, reporting edits and removal.
func ruleRow(fields, ops []string, r *Rule, n int, say ruleCopy) (edited, remove bool) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		edited = choice.Dropdown(fmt.Sprintf(say.field, n), fields, &r.Field).Changed()
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		edited = choice.Dropdown(fmt.Sprintf(say.op, n), ops, &r.Op).Changed() || edited
		// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep r.Value in a *ui.Signal and pass it
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		edited = ui.TextInput(&r.Value).Label(fmt.Sprintf(say.value, n)).Style(style.Grow(1)).Changed() || edited
		name := fmt.Sprintf(say.remove, n)
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		remove = b.Clicked()
	})
	return edited, remove
}

// rules checks rules use offered fields and operators.
func rules(component, label string, fields, ops []string, rs []Rule) {
	if len(fields) == 0 || len(ops) == 0 {
		panic(fmt.Sprintf("data: %s %q needs fields and operators", component, label))
	}
	unique(component, label, fields)
	unique(component, label, ops)
	for _, r := range rs {
		if !slices.Contains(fields, r.Field) || !slices.Contains(ops, r.Op) {
			panic(fmt.Sprintf("data: %s %q rules need an offered field and operator", component, label))
		}
	}
}

// marked highlights the query's words in s.
func marked(t *ui.Theme, s, query string) []ui.Span {
	low := []rune(s)
	for i, r := range low {
		low[i] = unicode.ToLower(r)
	}
	hit := make([]bool, len(low))
	for _, w := range strings.Fields(query) {
		wr := []rune(w)
		for i, r := range wr {
			wr[i] = unicode.ToLower(r)
		}
		for i := 0; i+len(wr) <= len(low); i++ {
			if slices.Equal(low[i:i+len(wr)], wr) {
				for k := i; k < i+len(wr); k++ {
					hit[k] = true
				}
			}
		}
	}
	rs := []rune(s)
	var spans []ui.Span
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && hit[j] == hit[i] {
			j++
		}
		sp := ui.Span{Text: string(rs[i:j])}
		if hit[i] {
			sp.Background, sp.Weight, sp.Radius = t.Warning.Alpha(0.3), 600, t.Space(0.5)
		}
		spans = append(spans, sp)
		i = j
	}
	return spans
}

// pill is a small ghost button; caller cues.
func pill(label string) bool {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Key(label).Label(label).Style(style.Padding(t.Space(1), t.Space(2.5)), style.Radius(t.Radius)))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.Accent)).
		Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.FontSize(t.Rem(0.85)))
		})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	return b.Clicked()
}

// actionsValid checks actions have labels and known icons.
func actionsValid(component string, actions []Action) {
	if len(actions) == 0 {
		panic(fmt.Sprintf("data: %s needs actions", component))
	}
	for _, a := range actions {
		if a.Label == "" {
			panic(fmt.Sprintf("data: %s actions need labels", component))
		}
		icon.Must(a.Icon)
	}
}

// slides glides a list row from its old index i.
func slides(row ui.Element, i int) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	slot := ui.Local(row, "slot", func() int { return i })
	from := ui.Local(row, "from", func() float32 { return 0 })
	start := ui.Local(row, "start", func() time.Time { return time.Time{} })
	h := row.LayoutBounds().H
	kit.Settle(row, []float32{h}, func() []float32 { return []float32{row.LayoutBounds().H} })
	off := float32(0)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if k := float32(c.Now().Sub(*start)) / float32(260*time.Millisecond); k < 1 && !c.Preferences().ReduceMotion {
		off = *from * (1 - ui.EaseOut(k))
	}
	if *slot != i {
		// Start from where the row shows now.
		*from, *start, *slot = off+float32(*slot-i)*h, c.Now(), i
		off = *from
	}
	if off != 0 {
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
	}
	return row.Style(style.Translate(0, off))
}

// menu toggles a panel of actions under trigger b.
func menu(root, b ui.Element, component, label string, actions []Action, open *bool, pick func(i int)) {
	c := ui.Current()
	t := c.Theme()
	b.OnClick(func() {
		*open = !*open
		root.SetChanged()
		if *open {
			sound.Play(sound.Open)
		}
		kit.Log(component, "toggled", "open", *open)
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if ui.PopoverBase(b, open, func(panel ui.Element) {
		panel.Style(style.Margin(t.Space(1), 0, 0, 0)).Style(style.Width(t.Space(48))).Style(style.Padding(t.Space(1))).Style(style.Radius(t.Radius)).Style(style.Background(style.Palette.Background)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Style(style.Shadow(style.BoxShadow{X: 0, Y: t.Space(2), Blur: t.Space(6), Spread: 0, Color: kit.Shade(0.16)})).Style(style.Origin(1, 0)).Role(ui.RoleMenu).Label(label)
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(panel, style.Transform{Scale: 0.95}, 0)
		ui.Column().Style(style.Width(style.Fill)).FocusGroup(ui.Vertical).Children(func() {
			for i, a := range actions {
				item := kit.Press(ui.ButtonBase().Label(a.Label).Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius))).Key(i)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				item.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(item.Hovered())) }, ui.Snappy).Get)).Children(func() {
					ui.Icon(icon.Must(a.Icon)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
					ui.Text(a.Label)
				})
				// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				item.OnClick(func() {
					*open = false
					root.SetChanged()
					pick(i)
				})
			}
		})
	}).Dismissed() {
		root.SetChanged()
		kit.Log(component, "dismissed")
	}
}

// bar is a pill filled to frac; it grows in.
func bar(label string, frac float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	rad := t.Space(0.75)
	// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	track := ui.Box().Style(style.Grow(1), style.Height(t.Space(1.5)), style.Radius(rad), style.Background(style.Palette.Border), style.Overflow(style.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, float64(frac))
	return track.Children(func() {
		// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		fill := ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(0), style.Bottom(0), style.Radius(rad))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		grow := fill.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		fill.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get)).Style(style.Width(style.Percent(100 * grow * fill.AnimateTo("w", frac, ui.Smooth))))
	})
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// body builds n rows, scrolling within h if set.
func body(root ui.Element, list *ui.ListState, n int, h float32, row func(i int)) ui.Element {
	c := ui.Current()
	if h < 0 || !finite(h) {
		panic("data: Height must be finite and not negative")
	}
	if h > 0 {
		root.Style(style.Height(h))
		return ui.List(list, n, row).Style(style.Width(style.Fill), style.Grow(1))
	}
	// An unsized ui.List clips rows it has not measured yet.
	return ui.Column().Style(style.Width(style.Fill)).Children(func() {
		for i := range n {
			if list.Key != nil {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(list.Key(i))
			} else {
				c.Key(i)
			}
			ui.Column().Style(style.Width(style.Fill)).Children(func() { row(i) })
		}
	})
}
