// Package mail holds mail and communication components.
package mail

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mail is one message summary and body; Attached marks files.
type Mail struct {
	ID, Sender, Subject, Preview, Body, Time string
	Unread, Attached                         bool
}

// Contact is a person; Phone and Role are optional.
type Contact struct {
	ID, Name, Email, Phone, Role string
}

// Participant is one call participant.
type Participant struct {
	ID, Name        string
	Muted, Speaking bool
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func validMail(component string, m Mail) {
	if m.ID == "" || m.Sender == "" || m.Subject == "" || m.Time == "" {
		panic(fmt.Sprintf("mail: %s message %q needs id, sender, subject, and time", component, m.ID))
	}
}

func validContact(component string, p Contact) {
	if p.ID == "" || p.Name == "" || p.Email == "" {
		panic(fmt.Sprintf("mail: %s contact %q needs id, name, and email", component, p.ID))
	}
}

// unique panics when names repeat or are empty.
func unique(component string, names []string) {
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			panic(fmt.Sprintf("mail: %s has an empty or repeated %q", component, name))
		}
		seen[name] = true
	}
}

// ptrValue mirrors host *T in a signal, writing back as the signal moves: the
// component owns the click, the host owns the field. It also follows the
// host's own writes each frame, so a field the app sets from outside reaches
// what binds to it.
//
// Polling and write-back are kit.MirrorPtr, the one Notification already
// uses for openedSig; this wrapper keeps the nil check and the panic that
// names the field. A signal seeded from *ptr cannot see a later host write
// on its own: a 1.0 view is assembled once.
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("mail: nil " + what + " state")
	}
	return kit.MirrorPtr(ptr)
}

// ptrString mirrors host *string in a signal.
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrBool mirrors host *bool in a signal.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrInt mirrors host *int in a signal.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// ptrTime mirrors host *time.Time in a signal.
func ptrTime(ptr *time.Time) *ui.Signal[time.Time] { return ptrValue(ptr, "time") }

// ptrSlice mirrors host *[]T in a signal, comparing by element. A slice is not
// comparable, so the signal brings its own equality; kit.MirrorPtr cannot
// carry it, whose type parameter asks for a comparable value.
//
// The value is copied in both directions. A component that flips an entry
// sets a fresh slice, and the host may also edit the array it already has:
// reading that in place would compare the slice with itself, so the poll
// keeps its own copy and the bindings do wake. The poll never stops on its
// own either - ui.OnFrame used to, on the first frame it found no change.
func ptrSlice[T comparable](ptr *[]T, what string) *ui.Signal[[]T] {
	if ptr == nil {
		panic("mail: nil " + what + " state")
	}
	same := func(a, b []T) bool { return slices.Equal(a, b) }
	sig := ui.NewSignalFunc(slices.Clone(*ptr), same)
	ui.WatchFunc(sig.Get, func(v, _ []T) { *ptr = slices.Clone(v) }, same)
	kit.EveryTick(func() {
		if same(sig.Peek(), *ptr) {
			return
		}
		sig.Set(slices.Clone(*ptr))
	})
	return sig
}

// ptrMap mirrors host *map[K]V in a signal. A map is not comparable either,
// so the signal compares by content, and kit.MirrorPtr cannot carry it.
//
// Copied on the way in and out, as in ptrSlice: toggling an entry sets a
// fresh map, and a host that edits the map it holds is followed, because the
// poll compares content rather than identity.
func ptrMap[K, V comparable](ptr *map[K]V, what string) *ui.Signal[map[K]V] {
	if ptr == nil {
		panic("mail: nil " + what + " state")
	}
	same := func(a, b map[K]V) bool { return maps.Equal(a, b) }
	sig := ui.NewSignalFunc(maps.Clone(*ptr), same)
	ui.WatchFunc(sig.Get, func(v, _ map[K]V) { *ptr = maps.Clone(v) }, same)
	kit.EveryTick(func() {
		if same(sig.Peek(), *ptr) {
			return
		}
		sig.Set(maps.Clone(*ptr))
	})
	return sig
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}

// glyph is a small icon in the current text color.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// tile is a tinted rounded icon square.
func tile(name string, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { glyph(name, 16) })
}

// avatar is a person's circle, units theme spaces wide.
func avatar(name string, units float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return display.Avatar(name, nil).Style(style.Width(t.Space(units)), style.Height(t.Space(units))).Style(style.FontSize(t.Rem(units*0.08)), style.NoShrink(true), style.AlignSelf(style.Center))
}

// rowInk is a row's animated hover and selected tint; on rides a binding, so a
// selection the host moves reaches the row without assembling it again.
func rowInk(t *ui.Theme, e ui.Element, on func() bool) ui.Element {
	hot := kit.Hover(e)
	return e.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.Background.Mix(t.SurfaceHover, unit(hot.Get())).Mix(t.Accent.Alpha(0.1), unit(on()))
	}, ui.Snappy).Get))
}

// row is a full-width pressable list row.
func row(label string, on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius)).Checked(on))
	return rowInk(t, b, on)
}

// toggle is a labeled switch with a sliding knob.
func toggle(label string, on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(9)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Radius(999)).Checked(on))
	return track(b, on, kit.Hover(b))
}

// track paints e as a switch with a sliding knob; on and hover stay bindings,
// so the knob follows the state without the view running again.
func track(e ui.Element, on func() bool, hover *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	e.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover.Get())).Mix(t.Accent, unit(on()))
	}, ui.Snappy).Get))
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	pad := t.Space(0.5)
	return e.Draw(func(p *ui.Painter, r ui.Rect) {
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x.Peek()*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, style.Palette.Background, d/2)
	})
}

// roundAction is a round icon button captioned below.
func roundAction(label, mark string, bg, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Direction(style.Vertical), style.Align(style.Center), style.Gap(t.Space(1.5)), style.NoShrink(true)))
	hover := kit.Hover(b)
	return b.Children(func() {
		circle := ui.Box().Style(style.Width(t.Space(12)), style.Height(t.Space(12))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.TextColor(ink))
		circle.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg.Mix(t.Text, 0.1*unit(hover.Get())) }, ui.Snappy).Get)).Children(func() {
			kit.Arrive(glyph(mark, 18), style.Transform{Scale: 0.6}, 0).Key(mark)
		})
		ui.Text(label).Style(style.FontSize(t.Rem(0.72)), style.NoShrink(true))
	})
}

// timeChoice is a row offering one time; on rides a binding and off disables
// the choice, as a time already gone cannot be picked.
func timeChoice(label, mark, when string, on func() bool, off bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := row(label, on).Disabled(off)
	b.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
			glyph(mark, 16).Style(style.TextColor(style.Palette.Accent))
			ui.Text(label).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			kit.Muted(when).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
			ui.Show(on, func() {
				kit.Arrive(glyph("check", 14).Style(style.TextColor(style.Palette.Accent)), style.Transform{Scale: 0.5}, 0)
			})
		})
	})
	return b
}

func bytes(n int64) string {
	if n < 0 {
		panic("mail: attachment size must not be negative")
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	value := float64(n)
	for _, suffix := range []string{"KB", "MB", "GB", "TB"} {
		value /= unit
		if value < unit {
			return fmt.Sprintf("%.1f %s", value, suffix)
		}
	}
	return fmt.Sprintf("%.1f PB", value/unit)
}
