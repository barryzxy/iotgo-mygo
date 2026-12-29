package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	on := ptrBool(following)

	root := textBase(o.Follow).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}))
	root.Label(func() string {
		if on.Get() {
			return o.Following
		}
		return o.Follow
	})
	root.Style(s.Dynamic(func() s.Attr {
		if on.Get() {
			return s.Of(
				s.Background(theme.AccentSoft()),
				s.TextColor(s.Palette.Accent),
			)
		}
		return s.Of(
			surface(s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed),
			s.TextColor(s.Palette.Text),
		)
	}))
	root.Children(func() {
		ui.Text(func() string {
			if on.Get() {
				return o.Following
			}
			return o.Follow
		}).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
	})
	root.OnClick(func() {
		togglePtr(on, following)
		sound.Play(sound.Toggle)
		kit.Log("FollowButton", "toggled", "following", on.Get())
	})
	return root
}
