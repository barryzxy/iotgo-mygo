package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TourStep is one stop of a Tour.
type TourStep struct{ Title, Text string }

// TourOptions tune a Tour.
type TourOptions struct {
	Back, Next, Done string
}

// Tour spotlights anchors in turn, a card under each.
func Tour(label string, anchors []ui.Element, steps []TourStep, step *int, open *bool, o TourOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) == 0 || len(anchors) != len(steps) || step == nil || open == nil || !valid(*step, len(steps)) {
		panic(fmt.Sprintf("overlay: Tour %q needs an anchor per step, a step and open", label))
	}
	for _, s := range steps {
		if s.Title == "" {
			panic(fmt.Sprintf("overlay: Tour %q steps need titles", label))
		}
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	t := c.Theme()
	root := ui.Box()
	shown, last := *step, len(steps)-1
	move := func(to int) {
		*step = to
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Tour", "step", "index", to)
	}
	shut := func() {
		*open = false
		root.SetChanged()
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if *open {
		target := anchors[shown]
		r, pad := target.Bounds(), t.Space(2)
		ui.Overlay(func() {
			scrim := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0)).Modal().Role(ui.RoleDialog).Label(label)
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			x, y := scrim.AnimateTo("x", r.X-pad, ui.Snappy), scrim.AnimateTo("y", r.Y-pad, ui.Snappy)
			w, h := scrim.AnimateTo("w", r.W+2*pad, ui.Snappy), scrim.AnimateTo("h", r.H+2*pad, ui.Snappy)
			dim := kit.Shade(0.5)
			scrim.Draw(func(p *ui.Painter, b ui.Rect) {
				p.Fill(ui.Rect{X: b.X, Y: b.Y, W: b.W, H: y - b.Y}, dim, 0)
				p.Fill(ui.Rect{X: b.X, Y: y + h, W: b.W, H: b.Y + b.H - y - h}, dim, 0)
				p.Fill(ui.Rect{X: b.X, Y: y, W: x - b.X, H: h}, dim, 0)
				p.Fill(ui.Rect{X: x + w, Y: y, W: b.X + b.W - x - w, H: h}, dim, 0)
			})
			kit.Settle(scrim, []float32{r.X, r.Y, r.W, r.H}, func() []float32 {
				b := target.Bounds()
				return []float32{b.X, b.Y, b.W, b.H}
			})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(scrim, style.Transform{}, 0).Children(func() {
				// The card hangs off this, inside the modal's focus.
				// TODO(mygo 1.0): .Left(r.X) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(r.Y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(r.W) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Height(r.H) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				hole := ui.Box().Style(style.Position(style.Absolute), style.Left(r.X), style.Top(r.Y), style.Width(r.W), style.Height(r.H))
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(shown)
				// TODO(mygo 1.0): .Margin(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
				card := ui.Column().AttachTo(hole, style.AnchorBottom, style.AnchorTop).Style(style.Margin(t.Space(3), 0, 0, 0), style.Width(t.Space(72)), style.Padding(theme.InsetCard.Pad()), style.Gap(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.
					Background), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.2)}))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(card, style.Transform{Y: t.Space(2)}, 0).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf("%d / %d", shown+1, len(steps))).Style(style.FontSize(t.Rem(0.8)))
					ui.Text(steps[shown].Title).Style(style.FontWeight(style.Bold))
					kit.Muted(steps[shown].Text)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Justify(style.End)).Children(func() {
						// TODO(mygo 1.0): quiet no longer takes a context: give the key to the element it makes with .Key
						quiet(o.Back).Disabled(shown == 0).OnClick(func() {
							move(shown - 1)
						})
						if shown < last {
							// TODO(mygo 1.0): primary no longer takes a context: give the key to the element it makes with .Key
							primary(o.Next, style.Palette.Accent, style.Palette.AccentText).OnClick(func() {
								move(shown + 1)
							})
							return
						}
						// TODO(mygo 1.0): primary no longer takes a context: give the key to the element it makes with .Key
						primary(o.Done, style.Palette.Accent, style.Palette.AccentText).OnClick(func() {
							sound.Play(sound.Tick)
							shut()
						})
					})
				})
			})
			scrim.OverlayShortcut(0, ui.KeyEscape, func() {
				shut()
			})
		})
	}
	moved(root, *open, "Tour")
	return root
}
