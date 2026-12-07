package feedback

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BannerOptions tune a Banner.
type BannerOptions struct {
	// Tone colors the bar; ToneInfo when zero.
	Tone Tone
	// Close names the close button; "Dismiss" when empty.
	Close string
}

// Banner is a full-width bar that slides down.
func Banner(message, action string, open *bool, o BannerOptions) (root, act ui.Element) {
	c := ui.Current()
	if message == "" || open == nil {
		panic("feedback: Banner needs a message and open state")
	}
	if o.Close == "" {
		o.Close = "Dismiss"
	}
	t := c.Theme()
	col, glyph := look(t, o.Tone)
	root = ui.Column().Style(s.Width(s.Fill), s.Overflow(s.ClipY))
	root.Children(func() {
		if !*open {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("bar")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(col.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .BorderColor(col.Alpha(0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Background(col.Alpha(0.12)), s.BorderColor(col.Alpha(0.3)), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleStatus).Label(message)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		kit.Arrive(bar, s.Transform{Y: -t.Space(12)}, 0).Transition(collapse).Children(func() {
			// TODO(mygo 1.0): .TextColor(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(col))
			ui.Text(message).Style(s.Grow(1))
			if action != "" {
				act = button(action, true)
				if kit.Clicked(act, sound.Tap) {
					kit.Log("Banner", "action")
				}
			}
			if kit.Clicked(closer(o.Close), sound.Close) {
				*open = false
				root.SetChanged()
				kit.Log("Banner", "closed")
			}
		})
	})
	return root, act
}
