package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChecklistItem is one read-only checked row.
type ChecklistItem struct {
	Label string
	Done  bool
}

// Checklist fades rows in and grows their checks.
func Checklist(items []ChecklistItem) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
		for i, item := range items {
			item := item
			row := ui.Row().Key(i).Style(s.Gap(t.Space(2)), s.Align(s.Center))
			kit.Arrive(row, s.Transform{}, time.Duration(i)*40*time.Millisecond).Children(func() {
				mark := ui.Column().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				mark.Children(func() {
					check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Success))
					p := ui.AnimateTo(func() float32 { return unit(item.Done) }, ui.Snappy)
					check.Style(s.ScaleX(func() float32 { return p.Get() }), s.ScaleY(func() float32 { return p.Get() })).Style(ui.LiveOpacity(p))
				})
				ui.Text(item.Label)
			})
		}
	})
}
