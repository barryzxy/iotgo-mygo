package account

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasskeyOptions word the prompt.
type PasskeyOptions struct{ Title, Description, Add, Added string }

// Passkey adds a passkey; cue Success.
func Passkey(added *bool, o PasskeyOptions) ui.Element {
	c := ui.Current()
	if added == nil {
		panic("account: Passkey needs state")
	}
	def(&o.Title, "Add a passkey")
	def(&o.Description, "Sign in with your fingerprint, face or screen lock. No password to remember.")
	def(&o.Add, "Add passkey")
	def(&o.Added, "Added")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center))
	root.Children(func() {
		ink := s.Palette.Accent
		if *added {
			ink = s.Palette.Success
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*added)
		// TODO(mygo 1.0): .Background(ink.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		halo := ui.Box().Size(t.Space(18), t.Space(18)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.08)))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(halo, s.Transform{Scale: 0.7}, 0).Children(func() {
			// TODO(mygo 1.0): .Background(ink.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			disc := ui.Box().Size(t.Space(12), t.Space(12)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.16)), s.TextColor(ink))
			kit.Arrive(disc, s.Transform{Scale: 0.5}, 120*time.Millisecond).Children(func() {
				mark := "fingerprint"
				if *added {
					mark = "circle-check"
				}
				glyph(mark, 28)
			})
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.NoShrink(true))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Description).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true), s.TextAlign(s.Center), s.MaxWidth(t.Space(80)))
		label, mark := o.Add, "key-round"
		if *added {
			label, mark = o.Added, "check"
		}
		b := primary(label, mark).Disabled(*added)
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if b.Clicked() && !*added {
			*added = true
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("Passkey", "added")
		}
	})
	return root
}
