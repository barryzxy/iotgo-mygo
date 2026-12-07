package choice

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmojiRatingOptions tune an EmojiRating.
type EmojiRatingOptions struct {
	// Labels name the faces; Terrible to Great when zero.
	Labels [5]string
}

var faces = [5]string{"angry", "frown", "meh", "smile", "laugh"}

// EmojiRating is five faces; the chosen face grows.
func EmojiRating(label string, value *int, o EmojiRatingOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil || *value < 0 || *value > 5 {
		panic("choice: EmojiRating needs a label and a value from 0 to 5")
	}
	if o.Labels == ([5]string{}) {
		o.Labels = [5]string{"Terrible", "Bad", "Okay", "Good", "Great"}
	}
	distinct("EmojiRating", o.Labels[:])
	t := c.Theme()
	changed := false
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.RadioGroup(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, face := range faces {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.RadioBase(value, i+1).Label(o.Labels[i]).Style(s.Padding(t.Space(2)), s.Radius(999)).Tooltip(o.Labels[i])
			on := *value == i+1
			fg, bg := s.Palette.TextMuted, s.Color{}
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if on {
				fg, bg = s.Palette.Accent, s.Palette.Accent.Alpha(0.12)
			} else if b.Hovered() {
				fg = s.Palette.Text
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", bg, quick)).TextColor(b.AnimateColor("fg", fg, quick))
			b.Children(func() {
				pose := s.Transform{}
				if on {
					pose.Scale = 1.5
				}
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Icon(icon.Must(face)).Size(theme.IconSizePx, theme.IconSizePx).AnimatePose(pose, ui.Bouncy)
			})
			changed = kit.Changed(b, sound.Select) || changed
		}
	}).Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)))
	if changed {
		root.SetChanged()
		kit.Log("EmojiRating", "rated", "value", *value)
	}
	return root
}
