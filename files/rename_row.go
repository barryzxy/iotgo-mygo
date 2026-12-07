package files

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// flash is how long a rename glows.
const flash = 900 * time.Millisecond

// RenameRow edits a name in place and glows; cue Success.
func RenameRow(name *string) ui.Element {
	c := ui.Current()
	if name == nil || strings.TrimSpace(*name) == "" {
		panic("files: RenameRow needs a bound nonempty name")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.NewSignal[string](*name)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	saved := ui.NewSignal(time.Time{})
	glow := c.Now().Sub(*saved) < flash
	if glow {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(flash - c.Now().Sub(*saved))
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Success.Alpha(0.14), unit(glow)) }, ui.Smooth).Get))
	root.Children(func() {
		fileTile(FileItem{Name: *name}, t.Space(8))
		edit := ui.EditableText(name).Style(s.Grow(1), s.MinWidth(0))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if edit.Changed() {
			if strings.TrimSpace(*name) == "" {
				*name = last.Peek()
				kit.Log("RenameRow", "empty rejected")
			} else {
				last.Set(*name)
				*saved = c.Now()
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("RenameRow", "renamed", "runes", utf8.RuneCountInString(*name))
			}
		} else {
			last.Set(*name)
		}
		mark := ui.Icon(icon.Must("pencil")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		mark.Style(ui.LiveOpacity(mark.AnimateTo("hover", 0.4+0.6*unit(root.Hovered()), ui.Snappy)))
	})
	return root
}
