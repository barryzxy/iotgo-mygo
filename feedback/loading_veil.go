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

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
var fade = ui.ElementTransition{Exit: &ui.Motion{}}

// LoadingVeil dims its content under a spinner while loading.
func LoadingVeil(loading bool, o LoadingVeilOptions, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("feedback: LoadingVeil needs content")
	}
	if o.Label == "" {
		o.Label = "Loading"
	}
	t := c.Theme()
	root := ui.Box().Style(s.Radius(t.Radius), s.Overflow(s.Clip))
	if o.Lines > 0 || o.Avatar {
		return root.Children(func() {
			if loading {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("skeleton")
				if o.Avatar {
					SkeletonList(max(o.Lines, 1))
				} else {
					SkeletonText(o.Lines)
				}
				return
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Box().Children(content), s.Transform{}, 0)
		})
	}
	return root.Children(func() {
		content()
		if !loading {
			return
		}
		c.Key("veil")
		// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		veil := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Background.Alpha(0.7)))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		kit.Arrive(veil, s.Transform{}, 0).Transition(fade).Children(func() {
			Spinner(o.Label, SpinnerOptions{})
		})
	})
}
