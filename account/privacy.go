package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Setting is one on/off preference; Icon is optional.
type Setting struct {
	ID, Title, Detail, Icon string
	On                      bool
}

// PrivacyOptions word the card.
type PrivacyOptions struct{ Title string }

// Privacy toggles privacy settings; cue Toggle.
func Privacy(settings *[]Setting, o PrivacyOptions) ui.Element {
	c := ui.Current()
	if settings == nil || len(*settings) == 0 {
		panic("account: Privacy needs settings")
	}
	ids := make([]string, len(*settings))
	for i, s := range *settings {
		if s.Title == "" || s.Detail == "" {
			panic(fmt.Sprintf("account: Privacy %q needs a title and detail", s.ID))
		}
		ids[i] = s.ID
	}
	unique("Privacy", ids)
	def(&o.Title, "Privacy")
	t := c.Theme()
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("shield", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1.5)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, s := range *settings {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(s.ID)
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(s.Title).Style(style.Width(style.Fill), style.Padding(t.Space(2.5), t.Space(2)), style.Radius(t.Radius)).
					Role(ui.RoleSwitch).Checked(s.On))
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
						mark := s.Icon
						def(&mark, "eye")
						ink := style.Palette.TextMuted
						if s.On {
							ink = style.Palette.Accent
						}
						tile(mark, ink, t.Space(9))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(s.Title).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Width(style.Fill))
							kit.Muted(s.Detail).FontSize(t.Rem(0.75)).Wrap().FillWidth()
						})
						track(s.On, row.Hovered())
					})
				})
				if row.Clicked() {
					(*settings)[i].On = !s.On
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Privacy", "toggled", "index", i, "on", !s.On)
				}
			}
		})
	})
	return root
}
