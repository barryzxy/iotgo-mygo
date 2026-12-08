package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IDCard pairs an avatar and name with field rows.
func IDCard(name string, image *ui.Bitmap, fields []KeyValuePair) ui.Element {
	c := ui.Current()
	if len(fields) == 0 {
		panic("display: IDCard needs fields")
	}
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()))
	kit.Arrive(root, s.Transform{Y: 8}, 0).Children(func() {
		ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			avatarCircle(name, image, t.Space(10))
			ui.Text(name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)))
		})
		ui.Column().Style(s.Gap(t.Space(2))).Children(func() {
			for _, field := range fields {
				field := field
				KeyValue(field.Key, func() string { return field.Value })
			}
		})
	})
	return root
}
