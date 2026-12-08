package button

import (
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LikeButtonOptions tune a LikeButton.
type LikeButtonOptions struct {
	Label string
}

var likeBurstFrames = []ui.Keyframe{
	{At: 0, Value: 1},
	{At: 80 * time.Millisecond, Value: 1.35},
	{At: 200 * time.Millisecond, Value: 1},
}

// LikeButton fills and bursts a heart as its count rolls.
func LikeButton(liked *bool, count *int, o LikeButtonOptions) ui.Element {
	c := ui.Current()
	if liked == nil || count == nil || *count < 0 {
		panic("button: LikeButton needs state and a non-negative count")
	}
	if o.Label == "" {
		o.Label = "Like"
	}
	t := ui.Untrack(c.Theme)
	burst := ui.Keyframes(likeBurstFrames)

	root := textBase(o.Label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.OnClick(func() {
		*liked = !*liked
		if *liked {
			*count++
			burst.Play(likeBurstFrames)
		} else {
			*count--
		}
		sound.Play(sound.Pop)
		kit.Log("LikeButton", "toggled", "count", *count)
	})
	root.Children(func() {
		ui.Icon(func() *ui.SVG {
			if *liked {
				return icon.Filled("heart")
			}
			return icon.Must("heart")
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Dynamic(func() s.Attr {
			if *liked {
				return s.TextColor(s.Palette.Danger)
			}
			return s.Of()
		}), s.ScaleX(func() float32 { return burst.Get() }), s.ScaleY(func() float32 { return burst.Get() })).
			ContentTransition(ui.ContentTransition{})
		kit.Numeric(func() string { return strconv.Itoa(*count) }).Style(
			s.Padding(t.Space(0.5), t.Space(1)), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)),
		)
	})
	return root
}
