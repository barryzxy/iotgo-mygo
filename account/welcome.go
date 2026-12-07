package account

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Slide is one welcome page.
type Slide struct {
	Icon, Title, Text string
}

// WelcomeOptions word the buttons and the finished state.
type WelcomeOptions struct{ Next, Start, Skip, Done, DoneNote string }

// Welcome steps through slides, then shows done; cue Tap.
func Welcome(slides []Slide, page *int, o WelcomeOptions) ui.Element {
	c := ui.Current()
	if len(slides) == 0 || page == nil || *page < 0 || *page > len(slides) {
		panic("account: Welcome needs slides and a page within them")
	}
	for i, s := range slides {
		if s.Icon == "" || s.Title == "" || s.Text == "" {
			panic(fmt.Sprintf("account: Welcome slide %d %q needs an icon, title and text", i, s.Title))
		}
	}
	def(&o.Next, "Next")
	def(&o.Start, "Get started")
	def(&o.Skip, "Skip")
	def(&o.Done, "Welcome aboard")
	def(&o.DoneNote, "Your workspace is ready.")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(6), t.Space(5), t.Space(5), t.Space(5)), style.Align(style.Center))
	root.Children(func() {
		mark, title, text, ink := "party-popper", o.Done, o.DoneNote, style.Palette.Success
		if *page < len(slides) {
			s := slides[*page]
			mark, title, text, ink = s.Icon, s.Title, s.Text, style.Palette.Accent
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*page)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		face := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(face, style.Transform{X: t.Space(6)}, 0).Children(func() {
			// TODO(mygo 1.0): .Background(ink.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			halo := ui.Box().Size(t.Space(18), t.Space(18)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(ink.Alpha(0.1)), style.TextColor(ink))
			kit.Arrive(halo, style.Transform{Scale: 0.6, Rotate: -10}, 80*time.Millisecond).Children(func() { glyph(mark, 32) })
			// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(style.FontSize(t.Rem(1.15)), style.FontWeight(style.Bold), style.TextAlign(style.Center))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(text).Style(style.FontSize(t.Rem(0.85)), style.Wrap(true), style.TextAlign(style.Center), style.MaxWidth(t.Space(80)))
		})
		c.Key("dots")
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			for i := range slides {
				// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				d := ui.Box().Style(style.Height(t.Space(2)), style.Radius(999))
				// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				d.Width(d.AnimateTo("w", t.Space(2)+t.Space(4)*unit(i == *page), ui.Snappy))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				d.Background(d.AnimateColor("ink", t.Border.Mix(t.Accent, unit(i <= *page)), ui.Snappy))
			}
		})
		if *page == len(slides) {
			return
		}
		c.Key("actions")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			last := *page == len(slides)-1
			if !last {
				skip := outline(o.Skip, o.Skip, "", style.Palette.TextMuted)
				skip.OnClick(func() {
					*page = len(slides)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("Welcome", "skipped")
				})
			}
			label, arrow := o.Next, "arrow-right"
			if last {
				label, arrow = o.Start, "rocket"
			}
			c.Key("next")
			next := primary(label, arrow).Style(style.Grow(1))
			// TODO(mygo 1.0): this handler changes *page, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			next.OnClick(func() {
				*page++
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Welcome", "page", "index", *page)
			})
		})
	})
	return root
}
