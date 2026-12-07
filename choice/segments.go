package choice

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SegmentItem is a segment's label and optional Lucide icon.
type SegmentItem struct{ Label, Icon string }

type thumbMatch struct{ id uint64 }

// segmentControl is a segmented control whose thumb slides.
func segmentControl(component, label string, items []SegmentItem, selected *int, iconOnly bool) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || selected == nil || *selected < 0 || *selected >= len(items) {
		panic("choice: " + who(component, label) + " needs a label, items and a valid selection")
	}
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.Label
	}
	distinct(who(component, label), labels)
	t := c.Theme()
	parts := ui.SegmentedBase(selected)
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := parts.Track.Label(label).Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	id, r := root.ID(), t.Radius-t.Space(0.5)
	root.Children(func() {
		for i, item := range items {
			seg := parts.Segment().Label(item.Label).Style(s.Radius(r)).Key(item.Label)
			if iconOnly {
				seg.Tooltip(item.Label)
			}
			// One cell stacks the thumb under the label.
			seg.Children(func() {
				ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1)))).Children(func() {
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if i == *selected {
						// TODO(mygo 1.0): .Radius(r) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: thumbMatch{id}}) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Transition(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Key("thumb").Style(s.ColumnStart(1), s.RowStart(1), s.Radius(r), s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: kit.Shade(0.12)}), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true, Match: thumbMatch{id}}))
					}
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					face := ui.Row().Key("face").Style(s.ColumnStart(1), s.RowStart(1), s.Gap(t.Space(1.5)), s.Padding(t.Space(1), t.Space(3)), s.Align(s.Center))
					if iconOnly {
						// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
						face.Style(s.Padding(t.Space(1.5)))
					}
					face.Children(func() {
						if item.Icon != "" {
							ui.Icon(icon.Must(item.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						}
						if !iconOnly {
							ui.Text(item.Label).Style(s.SingleLine(true))
						}
					})
				})
			})
		}
	})
	kit.Change(root, sound.Select, func() {
		kit.Log(component, "selected", "index", *selected)
	})
	return root
}

// Segments is a segmented control whose thumb slides.
func Segments(label string, labels []string, selected *int) ui.Element {
	items := make([]SegmentItem, len(labels))
	for i, l := range labels {
		items[i] = SegmentItem{Label: l}
	}
	return segmentControl("Segments", label, items, selected, false)
}
