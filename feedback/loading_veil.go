package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadingVeilOptions tune a LoadingVeil.
type LoadingVeilOptions struct {
	// Label names the spinner; "Loading" when empty.
	Label string
	// Lines shows this many sheen lines instead of a spinner.
	Lines int
	// Avatar leads each skeleton row with a round block.
	Avatar bool
	// Fill lets the skeleton's and the content's own box take the height the veil
	// was given instead of the height its rows are worth. Set it when the content
	// holds something that scrolls (a table, a long list) and the caller already
	// stretched the veil itself with Grow(1) and MinHeight(0): those two styles
	// land on the veil's root, and without Fill they stop at the box this option
	// is about, so the table inside is laid out at its full natural height, never
	// overflows its own box, and has nothing left to scroll - the rows past the
	// clip are simply unreachable. Leave it unset where the veil sits in a box
	// sized by its content (a fixed plate, a card that grows), because there the
	// parent has no height to hand out and Grow would pinch the content to nil.
	Fill bool
}

// LoadingVeil dims its content under a spinner while loading.
func LoadingVeil(loading func() bool, o LoadingVeilOptions, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("feedback: LoadingVeil needs content")
	}
	if o.Label == "" {
		o.Label = "Loading"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Radius(t.Radius), s.Overflow(s.Clip))
	if o.Lines > 0 || o.Avatar {
		// Fill is applied to both branches and not only to the content: a veil that
		// hands out its height to the rows and then takes it back for the skeleton
		// would move the page under whoever is reading it.
		fill := func(e ui.Element) ui.Element {
			if o.Fill {
				return e.Style(s.Grow(1), s.MinHeight(0))
			}
			return e
		}
		return root.Children(func() {
			ui.Show(loading, func() {
				fill(ui.Box().Key("skeleton")).Children(func() {
					if o.Avatar {
						SkeletonList(max(o.Lines, 1))
					} else {
						SkeletonText(o.Lines)
					}
				})
			}, func() {
				kit.Arrive(fill(ui.Box().Children(content)), s.Transform{}, 0)
			})
		})
	}
	return root.Children(func() {
		content()
		ui.Show(loading, func() {
			veil := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Background.Alpha(0.7))).Key("veil")
			kit.Arrive(veil, s.Transform{}, 0).Style(fadeExit).Children(func() {
				Spinner(o.Label, SpinnerOptions{})
			})
		})
	})
}
