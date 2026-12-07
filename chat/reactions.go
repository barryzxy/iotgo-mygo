package chat

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Reaction is an emoji count; Mine when I gave it.
type Reaction struct {
	Emoji string
	Count int
	Mine  bool
}

// Reactions shows emoji counts; a tap toggles mine.
func Reactions(label string, items *[]Reaction) ui.Element {
	c := ui.Current()
	if label == "" || items == nil || len(*items) == 0 {
		panic(fmt.Sprintf("chat: Reactions %q needs a label and items", label))
	}
	for _, r := range *items {
		if r.Emoji == "" || r.Count < 0 || r.Mine && r.Count == 0 {
			panic(fmt.Sprintf("chat: Reactions %q items need an emoji and a count covering Mine", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Wrap(true)).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := range *items {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			r := &(*items)[i]
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(r.Emoji).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999)).Checked(r.Mine))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			bg, bd := t.Surface.Mix(t.SurfaceHover, unit(b.Hovered())), s.Palette.Border
			if r.Mine {
				bg, bd = s.Palette.Accent.Alpha(0.12), s.Palette.Accent
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return bd }, ui.Snappy).Get))
			// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
			pops := ui.Local(b, "pops", func() int { return 0 })
			// TODO(mygo 1.0): this handler changes r.Mine, r.Count, *pops, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				r.Mine = !r.Mine
				if r.Mine {
					r.Count++
				} else {
					r.Count--
				}
				*pops++
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("Reactions", "toggled", "index", i, "mine", r.Mine)
			})
			b.Children(func() {
				e := ui.Text(r.Emoji)
				if *pops > 0 {
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					k := 1 + 0.4*e.Keyframes(fmt.Sprint("pop.", *pops), []ui.Keyframe{{Value: 1}, {At: 220 * time.Millisecond, Value: 0, Ease: ui.EaseOut}})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					e.Style(s.ScaleX(k), s.ScaleY(k))
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(strconv.Itoa(r.Count)).Style(s.FontSize(t.Rem(0.85)))
			})
		}
	})
}
