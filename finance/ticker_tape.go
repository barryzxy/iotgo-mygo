package finance

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TickerTape scrolls a dark strip of quotes in a loop.
func TickerTape(items []TickerItem, currency string) ui.Element {
	c := ui.Current()
	if len(items) == 0 || currency == "" {
		panic("finance: TickerTape needs items and a currency")
	}
	for _, item := range items {
		if item.Symbol == "" || item.Price < 0 || !finite(item.Price) || !finite(item.Change) {
			panic(fmt.Sprintf("finance: TickerTape item %q needs a finite price and change", item.Symbol))
		}
	}
	t := c.Theme()
	fill, text := inversePair(t)
	// TODO(mygo 1.0): .Height(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(fill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(10)), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(fill), s.TextColor(text))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
	phase := root.Loop("tape", 12*time.Second, ui.Linear)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cycle := ui.Local(root, "cycle", func() float32 { return 0 })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		row := ui.Row().Style(s.Gap(t.Space(6)), s.Align(s.Center), s.Padding(0, t.Space(3)), s.Height(s.Fill)).Translate(-float32(phase)*(*cycle), 0)
		var first, second ui.Element
		row.Children(func() {
			for repeat := range 2 {
				for i, item := range items {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(repeat*len(items) + i)
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					itemRow := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center))
					if i == 0 {
						if repeat == 0 {
							first = itemRow
						} else {
							second = itemRow
						}
					}
					ink := changeInk(t, item.Change)
					glyph := "chevron-up"
					if item.Change < 0 {
						glyph = "chevron-down"
					}
					itemRow.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(item.Symbol).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(text.Alpha(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						money(item.Price, currency).Style(s.FontSize(t.Rem(0.85)), s.TextColor(text.Alpha(0.8)), s.NoShrink(true))
						// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Icon(icon.Must(glyph)).Size(12, 12).Style(s.TextColor(ink))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf("%+.2f%%", item.Change)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true))
					})
				}
			}
		})
		distance := second.LayoutBounds().X - first.LayoutBounds().X
		kit.Settle(root, []float32{distance}, func() []float32 {
			return []float32{second.LayoutBounds().X - first.LayoutBounds().X}
		})
		if distance > 0 {
			*cycle = distance
		}
	})
	return root
}
