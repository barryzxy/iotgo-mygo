package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LikeButtonOptions tune a LikeButton.
type LikeButtonOptions struct {
	// Label names the action.
	Label string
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
	t := c.Theme()
	root := textBase(o.Label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	run := ui.Local(root, "run", func() uint64 { return 0 })
	// TODO(mygo 1.0): this handler changes *liked, *count, (*run), which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*liked = !*liked
		if *liked {
			*count++
			(*run)++
		} else {
			*count--
		}
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("LikeButton", "toggled", "count", *count)
	})
	root.Children(func() {
		glyph := icon.Must("heart")
		if *liked {
			glyph = icon.Filled("heart")
		}
		heart := ui.Icon(glyph).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		if *liked {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			heart.Style(s.TextColor(s.Palette.Danger))
		}
		if *run > 0 {
			frames := []ui.Keyframe{{Value: 1}, {At: 80 * time.Millisecond, Value: 1.35}, {At: 200 * time.Millisecond, Value: 1}}
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			scale := heart.Keyframes("burst", frames, ui.KeyframeOptions{Run: *run})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			heart.Style(s.ScaleX(scale), s.ScaleY(scale))
		}
		heart.ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(strconv.Itoa(*count)).Style(s.Padding(t.Space(0.5), t.Space(1)), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)))
	})
	return root
}
