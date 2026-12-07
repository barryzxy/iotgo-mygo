package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepDialogOptions tune a StepDialog.
type StepDialogOptions struct {
	Back, Next, Done string
	// Count formats the step and total.
	Count string
}

// StepDialog pages through steps; page builds step i.
func StepDialog(title string, steps []string, step *int, open *bool, page func(i int), o StepDialogOptions) ui.Element {
	c := ui.Current()
	if title == "" || len(steps) == 0 || step == nil || open == nil || page == nil || !valid(*step, len(steps)) {
		panic(fmt.Sprintf("overlay: StepDialog %q needs steps, a step, open and a page", title))
	}
	for _, s := range steps {
		if s == "" {
			panic(fmt.Sprintf("overlay: StepDialog %q steps need names", title))
		}
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	def(&o.Count, "Step %d of %d")
	t := c.Theme()
	root := ui.Box()
	shown, last := *step, len(steps)-1
	turn := func(to int) {
		*step = to
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("StepDialog", "step", "index", to)
	}
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(110), title, nil, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
			for i := range steps {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				bar := ui.Box().Style(style.Grow(1), style.Height(t.Space(1)), style.Radius(999))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				bar.Background(bar.AnimateColor("bg", t.Border.Mix(t.Accent, unit(i <= shown)), ui.Snappy))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Count, shown+1, len(steps))).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(t.Rem(0.8)))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(steps[shown]).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
		})
		kit.Slide(shown, func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() { page(shown) })
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Justify(style.End)).Children(func() {
			// TODO(mygo 1.0): quiet no longer takes a context: give the key to the element it makes with .Key
			quiet(o.Back).Disabled(shown == 0).OnClick(func() {
				turn(shown - 1)
			})
			if shown < last {
				// TODO(mygo 1.0): primary no longer takes a context: give the key to the element it makes with .Key
				primary(o.Next, style.Palette.Accent, style.Palette.AccentText).OnClick(func() {
					turn(shown + 1)
				})
				return
			}
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			// TODO(mygo 1.0): primary no longer takes a context: give the key to the element it makes with .Key
			primary(o.Done, style.Palette.Accent, style.Palette.AccentText).OnClick(func() {
				*open = false
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("StepDialog", "done")
			})
		})
	}).Dismissed() {
		root.SetChanged()
	}
	moved(root, *open, "StepDialog")
	return root
}
