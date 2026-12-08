package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormError is a message and its field.
type FormError struct {
	Message string
	Field   ui.Element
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
		if e.Message == "" {
			panic("feedback: ErrorList errors need a message and a field")
		}
	}
	if o.Title == "" {
		o.Title = "Fix these fields"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
		Danger.Alpha(0.06)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Danger.Alpha(0.3))).Role(ui.RoleStatus).Label(o.Title)
	kit.Arrive(root, s.Transform{Y: -t.Space(1.5)}, 0)
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(2)), s.Margin(0, 0, t.Space(1), 0)).Children(func() {
			ui.Icon(icon.Must("circle-alert")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Danger))
			ui.Text(o.Title).Style(s.FontWeight(s.Bold))
		})
		for i, e := range errors {
			b := ui.ButtonBase().Label(e.Message).Style(s.Justify(s.Start), s.Gap(t.Space(2)), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Key(i)
			b.Style(
				s.TextColor(t.Text.Mix(t.Danger, 0.4)),
				s.Hover(s.TextColor(s.Palette.Danger)),
			).Children(func() {
				ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(e.Message).Style(s.Underline(true))
			})
			kit.Click(b, sound.Tap, func() {
				e.Field.Focus()
				kit.Log("ErrorList", "focused", "index", i)
			})
		}
	})
}
