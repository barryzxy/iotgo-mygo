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
	root := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(10)), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(fill), s.TextColor(text))
	phase := root.Loop("tape", 12*time.Second, ui.Linear)
	cycle := ui.NewSignal[float32](0)
	root.Children(func() {
		row := ui.Row().Style(s.Gap(t.Space(6)), s.Align(s.Center), s.Padding(0, t.Space(3)), s.Height(s.Fill)).Style(s.Translate(-float32(phase)*(cycle.Peek()), 0))
		var first, second ui.Element
		row.Children(func() {
			for repeat := range 2 {
				for i, item := range items {
					itemRow := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center)).Key(repeat*len(items) + i)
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
						ui.Text(item.Symbol).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
						money(item.Price, currency).Style(s.FontSize(t.Rem(0.85)), s.TextColor(text.Alpha(0.8)), s.NoShrink(true))
						ui.Icon(icon.Must(glyph)).Style(s.Width(12), s.Height(12)).Style(s.TextColor(ink))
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
			cycle.Set(distance)
		}
	})
	return root
}
