// Package form holds form layouts, fields and whole forms.
package form

import (
	"regexp"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// primary is an accent button whose cue its form plays.
func primary(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3.5)), style.Radius(t.Radius))).
		Style(style.TextColor(style.Palette.AccentText))
	bg := style.Palette.Accent
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Pressed() {
		bg = style.Palette.AccentPressed
	} else if b.Hovered() {
		bg = style.Palette.AccentHover
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg }, ui.Snappy).Get)).Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
}

// plain is a quiet button; its form plays the cue.
func plain(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)))
	bg := style.Palette.Surface.Alpha(0)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		bg = style.Palette.Surface
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg }, ui.Snappy).Get)).Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
}

// cross is a remove button; its form plays the cue.
func cross(label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
	ink := style.Palette.TextMuted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		ink = style.Palette.Danger
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy).Get)).Children(func() {
		ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
	})
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// blank reports whether s holds only spaces.
func blank(s string) bool { return strings.TrimSpace(s) == "" }

// when is msg if bad, else empty.
func when(bad bool, msg string) string {
	if bad {
		return msg
	}
	return ""
}

// edited marks root changed when e changed.
func edited(root, e ui.Element) {
	e.OnChange(func() {
		root.SetChanged()
	})
}

// entry is a FieldGroup whose problem shows once focus leaves.
func entry(label, problem string, build func() ui.Element) ui.Element {
	c := ui.Current()
	box := ui.Column().Style(style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	left := ui.Local(box, "left", func() bool { return false })
	was := ui.Local(box, "focused", func() bool { return false })
	return box.Children(func() {
		FieldGroup(label, FieldGroupOptions{Error: when(*left, problem)}, func() {
			in := build()
			if *was && !in.Focused() && !*left {
				*left = true
				// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
				c.AnimationFrame()
			}
			*was = in.Focused()
		})
	})
}

// rows keeps a stable key per row while n changes.
type rows struct {
	ids  []int
	next int
}

// keys returns n row keys, renumbering after outside changes.
func (r *rows) keys(n int) []int {
	if len(r.ids) != n {
		r.ids = r.ids[:0]
		for range n {
			r.ids = append(r.ids, r.next)
			r.next++
		}
	}
	return r.ids
}

// add appends a key for a new last row.
func (r *rows) add() {
	r.ids = append(r.ids, r.next)
	r.next++
}

// drop removes row i's key.
func (r *rows) drop(i int) { r.ids = append(r.ids[:i], r.ids[i+1:]...) }

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// rowMotion slides rows in and collapses them out.
func rowMotion() ui.ElementTransition {
	c := ui.Current()
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	return ui.ElementTransition{Enter: &ui.Motion{Y: -c.Theme().Space(2)}, Exit: &ui.Motion{Collapse: true},
		Position: true}
}

// unit is 1 when on, else 0.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// bar is a bottom button row sliding up when shown.
func bar(shown bool, lead func(), back, ahead string) (backButton, aheadButton ui.Element) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(theme.InsetCard.Pad()), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Disabled(!shown)
	h := row.LayoutBounds().H
	kit.Settle(row, []float32{h}, func() []float32 { return []float32{row.LayoutBounds().H} })
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	row.Style(style.Translate(0, row.AnimateTo("slide", h*(1-unit(shown)), ui.Snappy)))
	row.Children(func() {
		ui.Box().Style(style.Grow(1)).Children(lead)
		backButton = plain(back)
		aheadButton = primary(ahead)
	})
	return backButton, aheadButton
}

// take keeps the first dropped file and cues Drop.
func take(root ui.Element, path *string, files []string, name string) {
	if len(files) == 0 {
		return
	}
	*path = files[0]
	root.SetChanged()
	sound.Play(sound.Drop)
	kit.Log(name, "dropped", "count", len(files))
}
