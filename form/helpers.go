// Package form holds form layouts, fields and whole forms.
package form

import (
	"regexp"
	"slices"
	"strings"
	"time"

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
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3.5)), style.Radius(t.Radius))).
		Style(style.TextColor(style.Palette.AccentText))
	bHot := kit.Hover(b)
	pressed := kit.Pressed(b)
	// The color reads the two signals, so hover and press recolour the face
	// without the form building it again.
	bg := func() style.Color {
		switch {
		case pressed.Get():
			return style.Palette.AccentPressed
		case bHot.Get():
			return style.Palette.AccentHover
		}
		return style.Palette.Accent
	}
	return b.Style(style.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
}

// plain is a quiet button; its form plays the cue.
func plain[V ui.StringValue](label V) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)))
	bHot := kit.Hover(b)
	bg := func() style.Color {
		if bHot.Get() {
			return style.Palette.Surface
		}
		return style.Palette.Surface.Alpha(0)
	}
	return b.Style(style.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
}

// cross is a remove button; its form plays the cue.
func cross(label string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
	bHot := kit.Hover(b)
	ink := func() style.Color {
		if bHot.Get() {
			return style.Palette.Danger
		}
		return style.Palette.TextMuted
	}
	return b.Style(style.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get)).Children(func() {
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

// ptrValue mirrors a caller's pointer as the signal a widget edits, both
// ways: an edit lands in the pointer, and a write the app made from outside
// reaches the view a moment later, as a view is made once in 1.0.
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("form: nil " + what + " state")
	}
	c := ui.Current()
	sig := ui.NewSignal(*ptr)
	last, alive := *ptr, true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(sig.Get, func(v, _ T) { *ptr, last = v, v })
	// The poll is the way back: nothing else carries the app's own write into
	// a view already made, and it stops when the form goes.
	var poll func()
	poll = func() {
		if !alive {
			return
		}
		if v := *ptr; v != last && v != sig.Peek() {
			sig.Set(v)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}

// ptrString mirrors a caller's string, for text inputs and picks.
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrList mirrors a caller's slice, which the widgets of a form rewrite in
// place: each edit lands in the caller's slice, and a write the app made from
// outside reaches the view a tick later.
func ptrList[T comparable](ptr *[]T) *ui.Signal[[]T] {
	if ptr == nil {
		panic("form: nil list state")
	}
	c := ui.Current()
	sig := ui.NewSignalFunc(slices.Clone(*ptr), slices.Equal)
	last, alive := slices.Clone(*ptr), true
	ui.OnCleanup(func() { alive = false })
	ui.WatchFunc(sig.Get, func(v, _ []T) { last, *ptr = slices.Clone(v), slices.Clone(v) }, slices.Equal)
	var poll func()
	poll = func() {
		if !alive {
			return
		}
		if v := slices.Clone(*ptr); !slices.Equal(v, last) {
			last = v
			sig.Set(v)
		}
		c.After(16*time.Millisecond, poll)
	}
	c.After(16*time.Millisecond, poll)
	return sig
}

// ptrInt mirrors a caller's int, for counts and chosen indices.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// ptrBool mirrors a caller's bool, for switches and checks.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrFloat mirrors a caller's float64, which number inputs take as float64.
func ptrFloat(ptr *float64) *ui.Signal[float64] { return ptrValue(ptr, "float64") }

// ptrTime mirrors a caller's moment, for date and time inputs.
func ptrTime(ptr *time.Time) *ui.Signal[time.Time] { return ptrValue(ptr, "time") }

// mirror copies the caller's pointer back after a widget writes it, for the
// widgets that keep their own signal on that pointer.
func mirror[T any](sig *ui.Signal[T], ptr *T) func() {
	return func() { sig.Set(*ptr) }
}

// entry is a FieldGroup whose problem shows once focus leaves.
func entry(label string, problem func() string, build func() ui.Element) ui.Element {
	// The view runs once, so the moment the reader leaves is a handler's
	// knowledge: the signal carries it, and the message follows the signal.
	left := ui.NewSignal(false)
	f := ui.Field(label, func() {
		in := build()
		in.OnFocusLeave(func() { left.Set(true) })
	}).Style(style.Width(style.Fill))
	f.Error(func() string {
		if !left.Get() {
			return ""
		}
		return problem()
	})
	return f.Element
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

// reset forgets every key, so the next keys(n) makes every row anew.
func (r *rows) reset() { r.ids = r.ids[:0] }

// at returns the index of key in the rows, or -1 once it went.
func (r *rows) at(key int) int {
	for i, id := range r.ids {
		if id == key {
			return i
		}
	}
	return -1
}

// rowMotion slides a row in from above and collapses it out.
func rowMotion() []style.Attr {
	d := ui.Untrack(ui.Current().Theme).Space(2)
	return []style.Attr{
		style.Enter(style.Y(-d), style.Opacity(0)),
		style.Exit(style.Y(-d), style.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true}),
	}
}

// bar is a bottom button row, slid out of the parent's clip while hidden.
func bar(shown func() bool, lead func(), back, ahead string) (backButton, aheadButton ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(theme.InsetCard.Pad()), style.Background(style.Palette.
		Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Disabled(func() bool { return !shown() })
	// The bar slides up as the form turns dirty and down as it turns clean.
	// It is posed from the flag on every build rather than made again for it:
	// an enter state plays for a row a laid-out parent gains, so a bar the
	// caller rebuilt comes in with its own parent and would appear instead.
	row.Style(style.Dynamic(func() style.Attr {
		at := style.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true, Opacity: true}))
		if !shown() {
			// The parent clips, so pushing the bar down by its own height hides
			// it without measuring the box, which is zero as the view is built.
			at = style.Of(at, style.TranslatePercent(0, 100), style.Opacity(0))
		}
		return at
	}))
	row.Children(func() {
		ui.Box().Style(style.Grow(1)).Children(lead)
		backButton = plain(back)
		aheadButton = primary(ahead)
	})
	return backButton, aheadButton
}

// drop keeps the first dropped file and cues Drop.
func drop(path *ui.Signal[string], files []string, name string) {
	if len(files) == 0 {
		return
	}
	path.Set(files[0])
	sound.Play(sound.Drop)
	kit.Log(name, "dropped", "count", len(files))
}
