package input

import (
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlugFieldOptions tune a SlugField.
type SlugFieldOptions struct {
	// Label is caller copy.
	Label string
}

// slugState is what a SlugField derives its slug from.
type slugState struct {
	title  string
	locked bool
}

// SlugField derives a slug from a title until locked.
//
// The title is read through a function, which is how a
// 1.0 view follows what the app renames; the slug and the lock
// are the app's own, mirrored by the field.
//
// Usage:
//
//	title := ui.NewSignal("My First Post")
//	input.SlugField(title.Get, &slug, &locked, input.SlugFieldOptions{})
func SlugField(title func() string, slug *string, locked *bool, o SlugFieldOptions) ui.Element {
	c := ui.Current()
	if title == nil {
		panic("input: SlugField needs a title")
	}
	if slug == nil || locked == nil {
		panic("input: SlugField needs slug and lock state")
	}
	if o.Label == "" {
		o.Label = "Slug"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	sig_locked := ptrBool(locked)
	sig_slug := ptrString(slug)
	// The slug follows the title until the field is locked, which is watched
	// rather than settled as the view is made: a 1.0 view runs once.
	ui.Watch(func() slugState {
		return slugState{title: title(), locked: sig_locked.Get()}
	}, func(now, was slugState) {
		if now.locked || now.title == was.title {
			return
		}
		if text := slugify(now.title); text != sig_slug.Peek() {
			sig_slug.Set(text)
		}
	})
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInputBase(sig_slug).Placeholder(o.Label).Style(style.Grow(1), style.Padding(t.Space(2), t.Space(3)))
			wireChanged(root, in, func() {
				sig_slug.Set(slugify(sig_slug.Get()))
				sig_locked.Set(true)
			})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			lock := ui.ButtonBase().Label("Lock "+o.Label).Style(style.Padding(t.Space(2)), style.TextColor(style.Palette.TextMuted))
			kit.Press(lock).Children(func() {
				// The glyph is a function of the lock, which is what an Icon
				// follows: picked once, it would stay open forever.
				ui.Icon(func() *ui.SVG {
					if sig_locked.Get() {
						return icon.Must("lock")
					}
					return icon.Must("lock-open")
				}).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
			kit.Click(lock, sound.Toggle, func() {
				sig_locked.Set(!sig_locked.Peek())
				root.SetChanged()
				kit.Log("SlugField", "locked", "locked", sig_locked.Peek())
			})
		})
	})
}

// slugify writes lower-case words joined by hyphens.
func slugify(s string) string {
	var out strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			out.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(out.String(), "-")
}
