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
	t := ui.Untrack(c.Theme)
	sel := ptrInt(value)
	var group ui.Element
	group = ui.RadioGroup(func() {
		for i, face := range faces {
			v := i + 1
			b := ui.RadioBase(sel, v).Label(o.Labels[i]).Style(s.Padding(t.Space(2)), s.Radius(999)).Tooltip(o.Labels[i]).Key(i)
			b.Style(s.Dynamic(func() s.Attr {
				if sel.Get() == v {
					return s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
				}
				return s.Of(s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text)))
			}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			scale := ui.AnimateTo(func() float32 {
				if sel.Get() == v {
					return 1.5
				}
				return 1
			}, ui.Bouncy)
			b.Children(func() {
				ui.Icon(icon.Must(face)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Scale(func() float32 { return scale.Get() }), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Bouncy}))
			})
			kit.Change(b, sound.Select, func() {
				group.SetChanged()
				kit.Log("EmojiRating", "rated", "value", sel.Get())
			})
		}
	})
	return group.Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)))
}
