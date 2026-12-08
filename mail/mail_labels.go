package mail

import (
	"fmt"
	"maps"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MailLabel is one colored mail label.
type MailLabel struct {
	ID, Name string
	Color    s.Color
}

// MailLabels toggles colored labels; cue Toggle.
func MailLabels(labels []MailLabel, selected *map[string]bool) ui.Element {
	c := ui.Current()
	if len(labels) == 0 || selected == nil || *selected == nil {
		panic("mail: MailLabels needs labels and state")
	}
	ids := make([]string, len(labels))
	for i, label := range labels {
		if label.Name == "" {
			panic(fmt.Sprintf("mail: MailLabels label %q needs a name", label.ID))
		}
		ids[i] = label.ID
	}
	unique("MailLabels", ids)
	t := ui.Untrack(c.Theme)
	// on mirrors *selected; a toggle sets a fresh map, as a write through the
	// one the signal holds would be invisible to it.
	on := ptrMap(selected, "labels")
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	// The name's room comes from the row's laid-out width, which is 0 while the
	// view assembles: room is measured again on the first paint and the bound
	// MaxWidth below follows it.
	room := ui.NewSignal(root.LayoutBounds().W)
	kit.Settle(root, []float32{room.Peek()}, func() []float32 {
		room.Set(root.LayoutBounds().W)
		return []float32{room.Peek()}
	})
	// Padding, dot, check and gaps around the name.
	text := func() float32 { return max(0, room.Get()-t.Space(10)-14) }
	root.Children(func() {
		for i, label := range labels {
			checked := func() bool { return on.Get()[label.ID] }
			chip := kit.Press(ui.ButtonBase().Label(label.Name).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).Checked(checked)).Key(label.ID)
			chipHot := kit.Hover(chip)

			chip.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(chipHot.Get())).Mix(label.Color.Alpha(0.14), unit(checked()))
			}, ui.Snappy).Get))
			chip.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(label.Color, unit(checked())) }, ui.Snappy).Get))
			kit.Stagger(root, chip, i).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(label.Color))
					ui.Text(label.Name).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true), s.MaxWidth(text), s.SingleLine(true))
					ui.Show(checked, func() {
						kit.Arrive(glyph("check", 12).Style(s.TextColor(label.Color)), s.Transform{Scale: 0.4}, 0)
					})
				})
			})
			kit.Click(chip, sound.Toggle, func() {
				next := maps.Clone(on.Peek())
				if next == nil {
					next = map[string]bool{}
				}
				next[label.ID] = !next[label.ID]
				on.Set(next)
				root.SetChanged()
				kit.Log("MailLabels", "toggled", "index", i, "on", next[label.ID])
			})
		}
	})
	return root
}
