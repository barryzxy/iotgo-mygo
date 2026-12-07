package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FollowButtonOptions tune a FollowButton.
type FollowButtonOptions struct {
	// Follow and Following label the two states.
	Follow, Following string
}

// FollowButton swaps labels with a width transition.
func FollowButton(following *bool, o FollowButtonOptions) ui.Element {
	if following == nil {
		panic("button: FollowButton needs state")
	}
	if o.Follow == "" {
		o.Follow = "Follow"
	}
	if o.Following == "" {
		o.Following = "Following"
	}

	root := textBase(o.Follow).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))
	root.Children(func() {
		label, bg, fg := o.Follow, s.Palette.Surface, s.Palette.Text
		if *following {
			label, bg, fg = o.Following, s.Palette.Accent.Alpha(0.14), s.Palette.Accent
		}
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): .Background(root.AnimateColor("bg", bg, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		root.Label(label).Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get), s.TextColor(fg))
		ui.Text(label).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
	})
	// TODO(mygo 1.0): this handler changes *following, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*following = !*following
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("FollowButton", "toggled", "following", *following)
	})
	return root
}
