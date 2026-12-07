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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3))).Role(ui.RoleList).Label(label)
	shown := *chosen
	return root.Children(func() {
		for i, e := range entries {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(e.Title)
			on := i == shown
			// TODO(mygo 1.0): .Width(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(e.Title).Style(s.Width(t.Space(56)), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})).Checked(on)).Column().AlignItems(s.Stretch)
			b.Translate(0, -t.Space(1)*b.AnimateTo("lift", unit(b.Hovered()), ui.Snappy)).
				Border(1, b.AnimateColor("edge", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(b, s.Transform{Y: t.Space(3)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Text(e.Title).Style(s.FontWeight(s.Bold))
				for k, f := range e.Fields {
					c.Key(k)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
						kit.Muted(f.Key).Grow(1).SingleLine()
						ui.Text(f.Value).Style(s.SingleLine(true))
					})
				}
			})
			if b.Clicked() {
				*chosen = i
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("DataCards", "chose", "index", i)
			}
		}
	})
}
