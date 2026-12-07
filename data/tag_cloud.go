package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tag is a word and its weight, zero or more.
type Tag struct {
	Text   string
	Weight float64
}

// TagCloud sizes words by weight.
func TagCloud(label string, tags []Tag, chosen *int) ui.Element {
	c := ui.Current()
	if label == "" || len(tags) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(tags) {
		panic(fmt.Sprintf("data: TagCloud %q needs tags and a choice or -1", label))
	}
	var words []string
	lo, hi := tags[0].Weight, tags[0].Weight
	for _, tg := range tags {
		if !finite64(tg.Weight) || tg.Weight < 0 {
			panic(fmt.Sprintf("data: TagCloud %q weights must be finite and not negative", label))
		}
		words = append(words, tg.Text)
		lo, hi = min(lo, tg.Weight), max(hi, tg.Weight)
	}
	unique("TagCloud", label, words)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleList).Label(label).FocusGroup(ui.Horizontal)
	shown := *chosen
	return root.Children(func() {
		for i, tg := range tags {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(tg.Text)
			k := float32(0.5)
			if hi > lo {
				k = float32((tg.Weight - lo) / (hi - lo))
			}
			on := i == shown
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(tg.Text).Style(s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(t.Radius)).Checked(on))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on || b.Hovered())) }, ui.Snappy).Get)).Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.12 * unit(on)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(b, s.Transform{Scale: 0.8}, time.Duration(i)*20*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8 + k)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(tg.Text).Style(s.FontSize(t.Rem(0.8+k)), s.FontWeight(s.Bold))
			})
			// TODO(mygo 1.0): this handler changes *chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*chosen = i
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("TagCloud", "chose", "index", i)
			})
		}
	})
}
