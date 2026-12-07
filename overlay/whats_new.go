package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature is one page of a WhatsNew.
type Feature struct{ Icon, Title, Text string }

// WhatsNewOptions tune a WhatsNew.
type WhatsNewOptions struct {
	Back, Next, Done string
}

// WhatsNew pages through new features in a modal.
func WhatsNew(title string, features []Feature, page *int, open *bool, o WhatsNewOptions) ui.Element {
	c := ui.Current()
	if title == "" || len(features) == 0 || page == nil || open == nil || !valid(*page, len(features)) {
		panic(fmt.Sprintf("overlay: WhatsNew %q needs features, a page and open", title))
	}
	for _, f := range features {
		if f.Title == "" {
			panic(fmt.Sprintf("overlay: WhatsNew %q features need titles", title))
		}
		icon.Must(f.Icon)
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	t := c.Theme()
	root := ui.Box()
	shown, last := *page, len(features)-1
	turn := func(to int) {
		*page = to
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("WhatsNew", "page", "index", to)
	}
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(110), title, nil, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)))
		kit.Slide(shown, func() {
			f := features[shown]
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2), 0)).Children(func() {
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Size(t.Space(12), t.Space(12)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
					ui.Icon(icon.Must(f.Icon)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.Accent))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(f.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.2)))
				kit.Muted(f.Text)
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Grow(1), s.Gap(t.Space(1.5))).Children(func() {
				for i := range features {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					dot := ui.Box()
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					k := dot.AnimateTo("on", unit(i == shown), ui.Snappy)
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
					dot.Size(t.Space(2)+k*t.Space(4), t.Space(2)).Radius(999).Background(t.Border.Mix(t.Accent, k))
				}
			})
			// TODO(mygo 1.0): quiet no longer takes a context: give the key to the element it makes with .Key
			quiet(o.Back).Disabled(shown == 0).OnClick(func() {
				turn(shown - 1)
			})
			if shown < last {
				// TODO(mygo 1.0): primary no longer takes a context: give the key to the element it makes with .Key
				primary(o.Next, s.Palette.Accent, s.Palette.AccentText).OnClick(func() {
					turn(shown + 1)
				})
				return
			}
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			button.Solid(c.Key("done"), o.Done).OnClick(func() {
				*open = false
				root.SetChanged()
			})
		})
	}).Dismissed() {
		root.SetChanged()
	}
	moved(root, *open, "WhatsNew")
	return root
}
