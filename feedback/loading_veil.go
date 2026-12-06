package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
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

var fade = ui.ElementTransition{Exit: &ui.Motion{}}

// LoadingVeil dims its content under a spinner while loading.
func LoadingVeil(c *ui.Context, loading bool, o LoadingVeilOptions, content func()) ui.Element {
	if content == nil {
		panic("feedback: LoadingVeil needs content")
	}
	if o.Label == "" {
		o.Label = "Loading"
	}
	t := c.Theme()
	root := ui.Box(c).Radius(t.Radius).Clip()
	if o.Lines > 0 || o.Avatar {
		return root.Children(func() {
			if loading {
				c.Key("skeleton")
				if o.Avatar {
					SkeletonList(c, max(o.Lines, 1))
				} else {
					SkeletonText(c, o.Lines)
				}
				return
			}
			kit.Arrive(ui.Box(c).Children(content), ui.Pose{Fade: 1}, 0)
		})
	}
	return root.Children(func() {
		content()
		if !loading {
			return
		}
		c.Key("veil")
		veil := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().Background(t.Background.Alpha(0.7))
		kit.Arrive(veil, ui.Pose{Fade: 1}, 0).Transition(fade).Children(func() {
			Spinner(c, o.Label, SpinnerOptions{})
		})
	})
}
