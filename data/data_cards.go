package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Entry is a titled record of key and value pairs.
type Entry struct {
	Title  string
	Fields []Pair
}

// DataCards lays records out as cards in a grid.
func DataCards(label string, entries []Entry, chosen *int) ui.Element {
	c := ui.Current()
	if label == "" || len(entries) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(entries) {
		panic(fmt.Sprintf("data: DataCards %q needs entries and a choice or -1", label))
	}
	var titles []string
	for _, e := range entries {
		titles = append(titles, e.Title)
	}
	unique("DataCards", label, titles)
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3))).Role(ui.RoleList).Label(label)
	shown := *chosen
	return root.Children(func() {
		for i, e := range entries {
			on := i == shown
			b := kit.Press(ui.ButtonBase().Label(e.Title).Style(s.Width(t.Space(56)), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Checked(on)).Style(s.Direction(s.Vertical), s.Align(s.Stretch)).Key(e.Title)
			bHot := kit.
				Hover(b)

			// The lift goes to the paint as an animated value, not read while
			// the card is made: the view is made once and would keep the pose.
			b.Style(ui.LivePose(ui.AnimatedPose{Y: ui.AnimateTo(func() float32 { return -t.Space(1) * unit(bHot.Get()) }, ui.Snappy)})).
				Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
			kit.Arrive(b, s.Transform{Y: t.Space(3)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Text(e.Title).Style(s.FontWeight(s.Bold))
				for k, f := range e.Fields {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
						kit.Muted(f.Key).Style(s.Grow(1), s.SingleLine(true))
						ui.Text(f.Value).Style(s.SingleLine(true))
					}).Key(k)
				}
			})
			b.OnClick(func() {
				*chosen = i
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("DataCards", "chose", "index", i)
			})
		}
	})
}
