package layout

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageHeaderOptions tune a PageHeader.
type PageHeaderOptions struct {
	// Subtitle shows under the title when set.
	Subtitle string
	// Actions fill the header's end when set.
	Actions func()
}

// PageHeader shows a title, subtitle and actions; title slides in.
func PageHeader(title string, o PageHeaderOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 与 PageFooter 同理：左右交给外壳的 gutter，这里只取档位的纵向呼吸。
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(theme.InsetCard.Pad(), 0)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(t.Space(1))).Children(func() {
			kit.Arrive(ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.6))), s.Transform{X: -8}, 0)
			if o.Subtitle != "" {
				kit.Arrive(kit.Muted(o.Subtitle), s.Transform{X: -8}, 60*time.Millisecond)
			}
		})
		if o.Actions != nil {
			ui.Row().Style(s.Gap(t.Space(2))).Children(o.Actions)
		}
	})
}
