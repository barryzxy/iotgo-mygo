package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// FormError is a message and its field's handle.
type FormError struct {
	Message string
	Field   *ui.Handle
}

// ErrorListOptions tune an ErrorList.
type ErrorListOptions struct {
	// Title heads the list; "Fix these fields" when empty.
	Title string
}

// ErrorList lists field errors; a click focuses the field.
func ErrorList(errors []FormError, o ErrorListOptions) ui.Element {
	c := ui.Current()
	if len(errors) == 0 {
		panic("feedback: ErrorList needs errors")
	}
	for _, e := range errors {
		if e.Message == "" || e.Field == nil {
			panic("feedback: ErrorList errors need a message and a field")
		}
	}
	if o.Title == "" {
		o.Title = "Fix these fields"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(s.Palette.Danger.Alpha(0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
		Danger.Alpha(0.06)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Danger.Alpha(0.3))).Role(ui.RoleStatus).Label(o.Title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(1.5)}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Margin(0, 0, t.Space(1), 0)).Children(func() {
			ui.Icon(icon.Must("circle-alert")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Danger))
			ui.Text(o.Title).Style(s.FontWeight(s.Bold))
		})
		for i, e := range errors {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.ButtonBase().Label(e.Message).Style(s.Justify(s.Start), s.Gap(t.Space(2)), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius))
			fg := t.Text.Mix(t.Danger, 0.4)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if b.Hovered() {
				fg = s.Palette.Danger
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.TextColor(b.AnimateColor("fg", fg, quick)).Children(func() {
				ui.Icon(icon.Must("arrow-right")).Size(theme.IconSizePx, theme.IconSizePx)
				ui.Text(e.Message).Style(s.Underline(true))
			})
			if kit.Clicked(b, sound.Tap) {
				e.Field.Focus()
				kit.Log("ErrorList", "focused", "index", i)
			}
		}
	})
}
