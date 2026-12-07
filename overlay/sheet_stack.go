package overlay

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SheetStackOptions tune a SheetStack.
type SheetStackOptions struct {
	// Close names each sheet's close button.
	Close string
}

// SheetStack stacks depth sheets, lower ones scaled back.
func SheetStack(titles []string, depth *int, page func(i int), o SheetStackOptions) ui.Element {
	c := ui.Current()
	if len(titles) == 0 || depth == nil || page == nil || *depth < 0 || *depth > len(titles) {
		panic("overlay: SheetStack needs titles, a depth 0..len(titles) and a page")
	}
	for _, s := range titles {
		if s == "" {
			panic("overlay: SheetStack titles need text")
		}
	}
	def(&o.Close, "Close")
	t := c.Theme()
	root := ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "depth", func() int { return 0 })
	pop := func() {
		*depth--
		root.SetChanged()
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if *depth > 0 {
		ui.Overlay(func() {
			back := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0)).Modal()
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			kit.Arrive(back.Style(style.Background(kit.Shade(0.3))), style.Transform{}, 0)
			back.Children(func() {
				for i := range *depth {
					under := float32(*depth - 1 - i)
					sheet := ui.Column().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(t.Space(16)), style.Bottom(0), style.Padding(t.Space(5)), style.Gap(t.Space(3)), style.Radius(t.Radius*2), style.Background(style.Palette.
						Background), style.Shadow(style.BoxShadow{X: 0, Y: -4, Blur: 24, Spread: 0, Color: kit.Shade(0.2)})).Role(ui.RoleDialog).Label(titles[i]).
						TransformOrigin(0.5, 0).Disabled(under > 0).Transition(ui.ElementTransition{Duration: 220 * time.Millisecond, Exit: &ui.Motion{Y: t.Space(100)}}).Key(i)
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					s := 1 - 0.05*sheet.AnimateTo("scale", under, ui.Snappy)
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					sheet.Style(style.Translate(0, -t.Space(3)*sheet.AnimateTo("lift", under, ui.Snappy))).Style(style.ScaleX(s), style.ScaleY(s))
					kit.Arrive(sheet, style.Transform{Y: t.Space(100)}, 0).Children(func() {
						heading(titles[i], o.Close).OnClick(func() {
							pop()
						})
						page(i)
					})
				}
				back.OverlayShortcut(0, ui.KeyEscape, func() {
					pop()
				})
			})
		})
	}
	switch {
	case *depth > *last:
		sound.Play(sound.Open)
		kit.Log("SheetStack", "depth", "count", *depth)
	case *depth < *last:
		sound.Play(sound.Close)
		kit.Log("SheetStack", "depth", "count", *depth)
	}
	*last = *depth
	return root
}
