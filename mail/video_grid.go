package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VideoGrid shows participant tiles and speaker rings.
func VideoGrid(participants []Participant) ui.Element {
	c := ui.Current()
	if len(participants) == 0 {
		panic("mail: VideoGrid needs participants")
	}
	ids := make([]string, len(participants))
	for i, p := range participants {
		if p.Name == "" {
			panic(fmt.Sprintf("mail: VideoGrid participant %q needs a name", p.ID))
		}
		ids[i] = p.ID
	}
	unique("VideoGrid", ids)
	t := ui.Untrack(c.Theme)
	cols := 3
	switch {
	case len(participants) == 1:
		cols = 1
	case len(participants) <= 4:
		cols = 2
	}
	root := ui.Box().Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, p := range participants {
			tile := ui.Box().Style(s.Height(t.Space(30)), s.Radius(t.Radius), s.Background(t.Text.Mix(t.Accent, 0.12)), s.Align(s.Center), s.Justify(s.Center)).Key(p.ID)
			// p 是装配期那份名单里的一条，说话与否下面也直接分支挑图标；读数里没有
			// 信号，这层补间每帧只重造同一个终值。
			tile.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Accent.Alpha(unit(p.Speaking))))
			// The tile is at its final width once laid out, so its name is capped
			// by a signal the paint pass keeps in step, not the width read while
			// the view is being made.
			room := ui.NewSignal(tile.LayoutBounds().W)
			kit.Settle(tile, []float32{room.Peek()}, func() []float32 {
				room.Set(tile.LayoutBounds().W)
				return []float32{room.Peek()}
			})
			// Insets, pill padding, icon and gap around the name.
			text := func() float32 { return min(t.Space(30), max(0, room.Get()-t.Space(10)-12)) }
			kit.Stagger(root, tile, i).Children(func() {
				avatar(p.Name, 14)
				pill := ui.Row().Style(s.Position(s.Absolute), s.Left(t.Space(2)), s.Bottom(t.Space(2)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
					Text.Alpha(0.55)), s.TextColor(s.Palette.
					Background))
				pill.Children(func() {
					switch {
					case p.Muted:
						glyph("mic-off", 12).Style(s.TextColor(t.Danger.Mix(t.Background, 0.3)))
					case p.Speaking:
						glyph("audio-lines", 12)
					}
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(text), s.SingleLine(true))
				})
			})
		}
	})
	return root
}
