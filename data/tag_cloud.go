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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleList).Label(label).FocusGroup(ui.Horizontal)
	// The chosen word is read as its tile paints: a pick made here
	// and a pick the app made from the outside both light the same
	// tile.
	shown := host(chosen)
	return root.Children(func() {
		for i, tg := range tags {
			k := float32(0.5)
			if hi > lo {
				k = float32((tg.Weight - lo) / (hi - lo))
			}
			on := func() bool { return shown.Get() == i }
			b := kit.Press(ui.ButtonBase().Label(tg.Text).Style(s.Padding(t.Space(0.5), t.Space(1.5)), s.Radius(t.Radius)).Checked(on)).Key(tg.Text)
			bHot := kit.
				Hover(b)

			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on() || bHot.Get())) }, ui.Snappy).Get)).Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.12 * unit(on())) }, ui.Snappy).Get))
			kit.Arrive(b, s.Transform{Scale: 0.8}, time.Duration(i)*20*time.Millisecond).Children(func() {
				ui.Text(tg.Text).Style(s.FontSize(t.Rem(0.8+k)), s.FontWeight(s.Bold))
			})
			b.OnClick(func() {
				shown.Set(i)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("TagCloud", "chose", "index", i)
			})
		}
	})
}
