package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HashtagOptions format the grouped post count.
type HashtagOptions struct{ Posts string }

// Hashtag opens a tag chip with count; cue Tap.
func Hashtag(tag string, count int, opened *bool, o HashtagOptions) ui.Element {
	c := ui.Current()
	if tag == "" || count < 0 || opened == nil {
		panic(fmt.Sprintf("social: Hashtag %q needs a count and state", tag))
	}
	def(&o.Posts, "%s posts")
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill))
	room := root.LayoutBounds().W
	kit.Settle(root, []float32{room}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// The count takes two fifths at most.
	counted := room * 0.4
	named := max(0, room-counted-t.Space(14))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chip := kit.Press(ui.ButtonBase().Label(tag).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(1)), s.Radius(999)).Checked(*opened))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		hover := unit(chip.Hovered())
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		chip.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.Accent.Alpha(0.08).Mix(s.Palette.Accent.Alpha(0.16), max(hover, unit(*opened)))
		}, ui.Snappy).Get))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(chip, s.Transform{Scale: 0.9}, 0).Children(func() {
			ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).Children(func() {
				glyph("hash", 14)
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(named) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(tag).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(named), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(counted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Posts, number(count))).Style(s.FontSize(t.Rem(0.78)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MaxWidth(counted), s.SingleLine(true))
		})
		// TODO(mygo 1.0): this handler changes *opened, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		chip.OnClick(func() {
			*opened = true
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("Hashtag", "opened", "count", count)
		})
	})
	return root
}
