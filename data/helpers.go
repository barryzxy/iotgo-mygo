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
	t := ui.Untrack(c.Theme)
	return e.Style(style.Width(style.Fill)).Style(style.Gap(t.Space(3))).Style(style.Align(style.Center)).Style(style.Padding(theme.InsetRow.Pad())).Children(func() {
		if lead != nil {
			lead()
		}
		for i, col := range cols {
			box := ui.Row().Style(style.Align(style.Center)).Key(i)
			if col.Width > 0 {
				box.Style(style.Width(col.Width)).Style(style.Shrink(0))
			} else {
				box.Style(style.Grow(1))
			}
			if col.End {
				box.Style(style.Justify(style.End))
			}
			box.Children(func() { cell(i) })
		}
	})
}

// frame is a table's bordered box.
func frame(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Role(ui.RoleGroup).Label(label)
}

// hovered is a row tinting on hover, or lit while lit says so. lit
// reads the state it stands for rather than the value it had when
// the row was built: a view is assembled once in 1.0, so a row that
// froze its look would never show the choice landing on it. nil
// leaves it to the hover alone.
func hovered(lit func() bool) ui.Element {
	r := ui.Row()
	rHot := kit.
		Hover(r)

	tint := ui.AnimateColorTo(func() style.Color {
		if lit != nil && lit() {
			return style.Palette.Accent.Alpha(0.1)
		}
		return style.Palette.SurfaceHover.Alpha(unit(rHot.Get()))
	}, ui.Snappy)
	return r.Style(style.Background(tint.Get))
}

// head shows column titles, sorting when sort is set.
func head(root ui.Element, component string, cols []Column, sort *ui.SortOrder, lead func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	line(ui.Row().Style(style.Background(style.Palette.Surface)), cols, lead, func(i int) {
		title := cols[i].Title
		if sort == nil {
			kit.Muted(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8)), style.SingleLine(true))
			return
		}
		// on reads the order as the arrow paints: a table rebuilt on a sort
		// keeps the pose it shows, and one the host keeps still turns.
		on := func() bool { return sort.Column == title }
		b := kit.Press(ui.ButtonBase().Label(title).Style(style.Gap(t.Space(1)), style.Align(style.Center), style.Radius(t.Radius)))
		b.Children(func() {
			ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			arrow := ui.Icon(icon.Must("arrow-up")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
			// The turn and the fade are animated values handed to the paint
			// rather than read as the element is made: a view is built once,
			// and what it read then would be the pose it kept.
			arrow.Style(style.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(on() && sort.Descending) }, ui.Snappy).Get)).
				Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return 0.25 + 0.75*unit(on()) }, ui.Snappy)))
		})
		b.OnClick(func() {
			*sort = ui.SortOrder{Column: title, Descending: on() && !sort.Descending}
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log(component, "sorted", "column", i, "descending", sort.Descending)
		})
	})
}

// branch is a tree row: indent, arrow, content. decorate gets the row
// itself before its content is built, to mark it as a drag source or
// a drop target; nil leaves the row as it is. open is the host's set
// of the paths it folded out. onFolded reports an arrow's turn: a host
// that hands over the rows lazily must re-flatten on the fold, and a
// view assembled once never learns of the set's change by itself.
func branch(root ui.Element, component, expand, path string, depth int, kids bool, open *ui.Set[string],
	decorate func(ui.Element), onFolded func(path string, open bool), content func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(0, t.Space(1), 0, t.Space(1)+t.Space(4)*float32(depth)))
	if decorate != nil {
		decorate(row)
	}
	row.Children(func() {
		if !kids {
			ui.Box().Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.NoShrink(true))
		} else {
			// The arrow's state is the set's, not the value it had at build
			// time: a branch opened elsewhere still turns its own arrow.
			folded := func() bool { return open.Has(path) }
			b := kit.Press(ui.ButtonBase().Label(expand).Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))).Expanded(folded)
			b.Children(func() { chevron(folded) })
			b.OnClick(func() {
				was := folded()
				toggle(open, path)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log(component, "toggled", "depth", depth, "open", !was)
				if onFolded != nil {
					onFolded(path, !was)
				}
			})
		}
		content()
	})
}

// kids folds a branch's children in and out as open says. 1.0 keeps the
// column alive while it is out, so the height it leaves from and returns to
// is the transition's own: ui.Show builds it the first time open is true.
func kids(open func() bool, children func()) {
	ui.Show(open, func() {
		ui.Column().Key("kids").Style(style.Width(style.Fill), style.Overflow(style.Clip), folds).Children(children)
	})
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

// chevron is an arrow turning open. open reads again each frame, since a view
// is built once in 1.0 and the turn would otherwise stay where it started.
func chevron(open func() bool) {
	turn := float32(90)
	if ui.Untrack(ui.Current().Direction) == ui.RightToLeft {
		turn = -90
	}
	ui.Icon(icon.Must("chevron-right")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted)).
		Style(style.Rotate(ui.AnimateTo(func() float32 { return turn * unit(open()) }, ui.Snappy).Get))
}

// folds is the bounce a branch's children arrive and leave with: they
// collapse from nothing rather than being cut off at the fold's edge.
var folds = style.Of(
	style.Enter(style.Collapse(true)),
	style.Exit(style.Collapse(true)),
	ui.Animate(&ui.Transition{Animation: ui.Bouncy, Size: true}),
)

// unfold is how a detail drops in and collapses out: the rows under it move
// rather than jump, which is what a 0.x transition with Enter and Exit named
// did. drop is the height it starts above its place.
func unfold(drop float32) style.Attr {
	return style.Of(
		style.Enter(style.Y(-drop)),
		style.Exit(style.Collapse(true)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}),
	)
}

// checkbox is a box whose mark pops in. mixed says the box stands
// for a set that is neither all in nor all out: the mark is a
// minus, and assistive technology hears the third state rather
// than a plain off.
func checkbox(label string, on *bool, mixed bool) ui.Element {
	if mixed {
		return triBox(label, bind(on), func() bool { return true })
	}
	return triBox(label, bind(on), nil)
}

// triBox is a check box over a state the component keeps elsewhere: on
// is the signal the box writes, and mixed, when given, says the box
// stands for part of a set. Both read again as the mark paints, since
// a view is built once in 1.0 and a mark frozen at build time would
// never show what the rows around it did.
func triBox(label string, on *ui.Signal[bool], mixed func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.CheckboxBase(on).Label(label)
	any := func() bool { return mixed != nil && mixed() }
	if mixed != nil {
		b.AccessMixed(any)
	}
	lit := func() float32 {
		if on.Get() || any() {
			return 1
		}
		return 0
	}
	tint := ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Accent, lit()) }, ui.Snappy)
	pop := ui.AnimateTo(lit, ui.Bouncy)
	b.Children(func() {
		mark := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4))).
			Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius/2), style.BorderWidth(1)).
			Style(style.Background(tint.Get)).
			Style(style.Dynamic(func() style.Attr {
				edge := t.Border
				if lit() > 0 {
					edge = t.Accent
				}
				return style.Of(style.BorderColor(edge))
			}), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
		mark.Children(func() {
			// The glyph is the icon's own value now, so the mark swaps from a
			// check to a dash instead of keeping the one the build chose.
			ui.Icon(func() *ui.SVG {
				if any() {
					return icon.Must("minus")
				}
				return icon.Must("check")
			}).Style(style.Width(12), style.Height(12)).Style(style.TextColor(style.Palette.AccentText)).
				Style(style.ScaleX(pop.Get), style.ScaleY(pop.Get)).ContentTransition(ui.ContentTransition{})
		})
	})
	return b
}

// mirror follows state the component works out from elsewhere — a
// set's membership, a row's count — as the signal the box writes. get
// reads again as what it reads changes, so a click in the box and a
// change outside it meet in one place.
//
// 起手那份是装配时抄下的快照，取它走 Untrack：get 闭着的往往是宿主的信号，装配体里
// 直接 Get 会被 1.0 记成「读一次就再也不跟」，而这里跟着 get 的是下面那条 Watch。
func mirror(get func() bool) *ui.Signal[bool] {
	sig := ui.NewSignal(ui.Untrack(get))
	ui.Watch(get, func(v, _ bool) { sig.Set(v) })
	return sig
}

// mark puts a box's new value into the set the box stands for: the
// box sets its signal before its change is reported, so the signal
// already holds what the user just did.
func mark[T comparable](set *ui.Set[T], k T, sig *ui.Signal[bool]) {
	if sig.Get() {
		set.Add(k)
	} else {
		set.Delete(k)
	}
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

// toggle flips k in s.
func toggle[K comparable](s *ui.Set[K], k K) {
	s.Toggle(k)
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

// ruleRow edits one rule, telling the caller what happened: 1.0's handlers
// run the caller's code, so a row reports an edit or a removal rather than
// answering with a bool the caller reads after the fact.
func ruleRow(fields, ops []string, r *Rule, n int, say ruleCopy, edited, removed func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
		// A choice reports the pick it made: the pointer it also writes lands
		// a tick after the handler, so the row writes the value it is told
		// before telling the caller the rule changed.
		pick := func(label string, options []string, into *string) {
			choice.Select(label, choice.SelectOptions[string]{Items: options, Selected: into, Changed: func(v string) {
				*into = v
				edited()
			}})
		}
		pick(fmt.Sprintf(say.field, n), fields, &r.Field)
		pick(fmt.Sprintf(say.op, n), ops, &r.Op)
		value := bind(&r.Value)
		ui.TextInput(value).Label(fmt.Sprintf(say.value, n)).Style(style.Grow(1)).OnChange(func() {
			// The field's signal already holds what was typed; the pointer it
			// mirrors lands a tick later.
			r.Value = value.Get()
			edited()
		})
		name := fmt.Sprintf(say.remove, n)
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
		bHot := kit.
			Hover(b)

		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
		})
		b.OnClick(removed)
	})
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
			// A span carries its look as style attributes in 1.0: the
			// highlight, the weight and the rounding that the 0.x fields set.
			sp.Style = style.Of(style.Background(t.Warning.Alpha(0.3)), style.FontWeight(600), style.Radius(t.Space(0.5)))
		}
		spans = append(spans, sp)
		i = j
	}
	return spans
}

// pill is a small ghost button; caller cues. on runs on the click: 1.0's
// click handler is the caller's code, so the button tells it rather than
// answering what it saw.
func pill(label string, on func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Key(label).Label(label).Style(style.Padding(t.Space(1), t.Space(2.5)), style.Radius(t.Radius)))
	bHot := kit.
		Hover(b)

	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.Accent)).
		Children(func() {
			ui.Text(label).Style(style.FontSize(t.Rem(0.85)))
		})
	if on != nil {
		b.OnClick(on)
	}
	return b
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

// settle is the glide a reordered row takes to its new place. 1.0 lists move
// keyed rows themselves (MoveAnimation), so a list that reorders gives this
// to its own MoveAnimation rather than moving rows by hand.
var settle = ui.Snappy

// menu toggles a panel of actions under trigger b. open is the host's flag;
// the popover owns the dismissals, so a close from the outside or from
// Escape is heard through the same signal the button writes.
func menu(root, b ui.Element, component, label string, actions []Action, open *bool, pick func(i int)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	shown := host(open)
	ui.Watch(shown.Get, func(v, was bool) {
		if was && !v {
			root.SetChanged()
			kit.Log(component, "dismissed")
		}
	})
	b.OnClick(func() {
		*open = !*open
		shown.Set(*open)
		root.SetChanged()
		if *open {
			sound.Play(sound.Open)
		}
		kit.Log(component, "toggled", "open", *open)
	})
	ui.PopoverBase(b, shown, func(panel ui.Element) {
		panel.Style(style.Margin(t.Space(1), 0, 0, 0)).Style(style.Width(t.Space(48))).Style(style.Padding(t.Space(1))).Style(style.Radius(t.Radius)).Style(style.Background(style.Palette.Background)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Style(style.Shadow(style.BoxShadow{X: 0, Y: t.Space(2), Blur: t.Space(6), Spread: 0, Color: kit.Shade(0.16)})).Style(style.Origin(1, 0)).Role(ui.RoleMenu).Label(label)
		kit.Arrive(panel, style.Transform{Scale: 0.95}, 0)
		ui.Column().Style(style.Width(style.Fill)).FocusGroup(ui.Vertical).Children(func() {
			for i, a := range actions {
				item := kit.Press(ui.ButtonBase().Label(a.Label).Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius))).Key(i)
				itemHot := kit.
					Hover(item)

				item.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get)).Children(func() {
					ui.Icon(icon.Must(a.Icon)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
					ui.Text(a.Label)
				})
				item.OnClick(func() {
					*open = false
					shown.Set(false)
					root.SetChanged()
					pick(i)
				})
			}
		})
	})
}

// bar is a pill filled to frac; it grows in.
func bar(label string, frac float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	rad := t.Space(0.75)
	track := ui.Box().Style(style.Grow(1), style.Height(t.Space(1.5)), style.Radius(rad), style.Background(style.Palette.Border), style.Overflow(style.Clip)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, float64(frac))
	return track.Children(func() {
		fill := ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(0), style.Bottom(0), style.Radius(rad))
		// 1.0 的关键帧属于值不属于元素：做一次，读出来的每一帧都跟着走，
		// 宽度按它和目标的补间合成，栏就从空长到 frac。
		grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		reach := ui.AnimateTo(func() float32 { return frac }, ui.Smooth)
		fill.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get)).
			Style(style.Width(func() style.Length { return style.Percent(100 * grow.Get() * reach.Get()) }))
	})
}

// track mirrors a slice the app and the component both rewrite: a 1.0 list
// takes its items from a signal, so a row moved or added outside the component
// reaches the list as a change of its items, carried here by a tick.
func track[T comparable](p *[]T) *ui.Signal[[]T] {
	if p == nil {
		panic("data: nil rows")
	}
	c := ui.Current()
	sig := ui.NewSignalFunc(slices.Clone(*p), slices.Equal)
	last, alive := slices.Clone(*p), true
	ui.OnCleanup(func() { alive = false })
	ui.WatchFunc(sig.Get, func(v, _ []T) { last = slices.Clone(v); *p = slices.Clone(v) }, slices.Equal)
	var poll func()
	poll = func() {
		if !alive {
			return
		}
		if v := slices.Clone(*p); !slices.Equal(v, last) {
			last = v
			sig.Set(v)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}

// body builds n rows: within h when it is above zero, in the room
// it is given when it is below, and all of them in a column when
// it is zero. p is what the rows of a list tell the component, a
// column taking no choice.
func body(root ui.Element, n int, h float32, p picks, row func(i int)) {
	if h != 0 {
		if h > 0 {
			root.Style(style.Height(h))
		}
		// A list scrolls the rows it is given, building only the ones in
		// view; the choice and the keys are its own.
		l := ui.List(index(n), func(i int) int { return i }, func(i int, _ ui.ListRow) { row(i) }).Style(style.Width(style.Fill), style.Grow(1))
		if h < 0 {
			l.Style(style.MinHeight(0))
		}
		if p.chosen != nil {
			l.Select(p.chosen)
		}
		if p.activate != nil {
			l.OnActivate(p.activate)
		}
		return
	}
	// An unsized list clips rows it has not measured yet, so the rows stand
	// in a column of their own and every one of them shows.
	ui.Column().Style(style.Width(style.Fill)).Children(func() {
		for i := range n {
			ui.Column().Key(i).Style(style.Width(style.Fill)).Children(func() { row(i) })
		}
	})
}

// rowsIn is body for rows the component works out itself: within h
// when it is above zero, and all of them in a column when it is
// zero. The items carry the keys, so a row that folds or moves keeps
// its place.
func rowsIn[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, h float32, row func(T)) {
	if h != 0 {
		l := ui.List(items, key, func(it T, _ ui.ListRow) { row(it) })
		if h > 0 {
			l.Style(style.Height(h))
		} else {
			l.Style(style.Grow(1), style.MinHeight(0))
		}
		return
	}
	ui.Column().Style(style.Width(style.Fill)).Children(func() {
		ui.For(items, key, func(it T) {
			ui.Column().Style(style.Width(style.Fill)).Children(func() { row(it) })
		})
	})
}

// index is the rows of a list built by count: the list keys them
// by the place they take, which is what the caller's row function
// names.
func index(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// bind mirrors what a widget writes into the pointer the component reads, as
// a check box or a list sets the signal it was given: 1.0 的绑定只认信号，
// 组件自己的字段要跟着走，才读得到用户刚做的改动。A field the app writes
// from the outside needs host, which follows both ways.
func bind[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("data: nil state")
	}
	sig := ui.NewSignal(*p)
	ui.Watch(sig.Get, func(v, _ T) { *p = v })
	return sig
}

// host mirrors a field either side writes, so a binding and the host agree:
// the widget's change lands in the pointer, and a value the app set from the
// outside reaches the view a tick later. A view is assembled once in 1.0, so
// nothing else would carry that write across.
func host[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("data: nil state")
	}
	c := ui.Current()
	sig := ui.NewSignal(*p)
	last, alive := *p, true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(sig.Get, func(v, _ T) { *p, last = v, v })
	var poll func()
	poll = func() {
		if !alive {
			return
		}
		if v := *p; v != last && v != sig.Peek() {
			sig.Set(v)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}
