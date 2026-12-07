package input

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"unicode"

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

// SlugField derives a slug from a title until locked.
func SlugField(title string, slug *string, locked *bool, o SlugFieldOptions) ui.Element {
	c := ui.Current()
	if slug == nil || locked == nil {
		panic("input: SlugField needs slug and lock state")
	}
	if o.Label == "" {
		o.Label = "Slug"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	lastTitle := ui.Local(root, "title", func() string { return "" })
	return root.Children(func() {
		ui.Text(o.Label).Style(style.FontWeight(500))
		if !*locked && title != *lastTitle {
			*slug = slugify(title)
		}
		*lastTitle = title
		row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		row.Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInputBase(slug).Placeholder(o.Label).Style(style.Grow(1), style.Padding(t.Space(2), t.Space(3)))
			if changed(root, in) {
				*slug = slugify(*slug)
				*locked = true
			}
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			lock := ui.ButtonBase().Label("Lock "+o.Label).Style(style.Padding(t.Space(2)), style.TextColor(style.Palette.TextMuted))
			kit.Press(lock).Children(func() {
				name := "lock-open"
				if *locked {
					name = "lock"
				}
				ui.Icon(icon.Must(name)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
			kit.Click(lock, sound.Toggle, func() {
				*locked = !*locked
				root.SetChanged()
				kit.Log("SlugField", "locked", "locked", *locked)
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
