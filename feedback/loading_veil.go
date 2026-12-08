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
		return root.Children(func() {
			ui.Show(loading, func() {
				ui.Box().Key("skeleton").Children(func() {
					if o.Avatar {
						SkeletonList(max(o.Lines, 1))
					} else {
						SkeletonText(o.Lines)
					}
				})
			}, func() {
				kit.Arrive(ui.Box().Children(content), s.Transform{}, 0)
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
