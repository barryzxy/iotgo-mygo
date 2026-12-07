package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Filter is a look ImageFilters applies.
type Filter uint8

const (
	Original Filter = iota
	Mono
	Soft
	Warm
	Cool
	Faded
	filterCount
)

// ImageFiltersOptions tune an ImageFilters.
type ImageFiltersOptions struct {
	// Names label the filters in order; English when empty.
	Names []string
	// Height of the preview; zero gives the default.
	Height float32
}

// ImageFilters previews filter presets on a thumbnail strip.
func ImageFilters(label string, image *ui.Bitmap, filter *Filter, o ImageFiltersOptions) ui.Element {
	c := ui.Current()
	pictures("ImageFilters", label, []*ui.Bitmap{image})
	if filter == nil || *filter >= filterCount || len(o.Names) != 0 && len(o.Names) != int(filterCount) {
		panic(fmt.Sprintf("media: ImageFilters %q needs a known filter and a name for each or none", label))
	}
	if len(o.Names) == 0 {
		o.Names = []string{"Original", "Mono", "Soft", "Warm", "Cool", "Faded"}
	}
	t := c.Theme()
	size("ImageFilters", label, &o.Height, t.Space(56))
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Label(label)
	shown := *filter
	pick := func(f Filter) {
		if f >= filterCount || f == shown {
			return
		}
		*filter, shown = f, f
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ImageFilters", "picked", "filter", int(f))
	}
	_, _, prev, next := ends()
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		main := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip))
		thumbs := make([]ui.Element, filterCount)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Children(func() {
			for f := range filterCount {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(int(f))
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(o.Names[f]).Style(s.Direction(s.Vertical), s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true)))
				thumbs[f] = b.Children(func() {
					ui.Box().Size(t.Space(16), t.Space(16)).Style(s.Radius(t.Radius), s.Overflow(s.Clip)).Children(func() { look(image, f) })
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Names[f]).Style(s.SingleLine(true), s.FontSize(t.Rem(0.75)))
				})
			}
		})
		for f, b := range thumbs {
			if b.Clicked() {
				pick(Filter(f))
			}
		}
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		switch {
		case strip.Shortcut(0, prev) && shown > 0:
			pick(shown - 1)
		case strip.Shortcut(0, next):
			pick(shown + 1)
		}
		for f, b := range thumbs {
			fg := s.Palette.TextMuted
			if Filter(f) == shown {
				fg = s.Palette.Accent
			}
			b.Checked(Filter(f) == shown).TextColor(b.AnimateColor("fg", fg, ui.Snappy))
		}
		main.Children(func() {
			c.Key(int(shown))
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			look(image, shown).Style(s.ColumnStart(1), s.RowStart(1)).Transition(fade)
		})
	})
}
