package marketing

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Showcase is one feature told beside its media.
type Showcase struct {
	Eyebrow, Title, Text string
	Points               []string
	Media                *ui.Bitmap
}

// FeatureRowOptions word the section.
type FeatureRowOptions struct{ Title, Text string }

// FeatureRow sets text beside media, sides alternating.
func FeatureRow(rows []Showcase, o FeatureRowOptions) ui.Element {
	c := ui.Current()
	if len(rows) == 0 {
		panic(fmt.Sprintf("marketing: FeatureRow %q needs rows", o.Title))
	}
	titles := make([]string, len(rows))
	for i, r := range rows {
		if r.Media == nil {
			panic(fmt.Sprintf("marketing: FeatureRow row %q needs media", r.Title))
		}
		unique("FeatureRow", r.Points)
		titles[i] = r.Title
	}
	unique("FeatureRow", titles)
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(6))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		for i, r := range rows {
			line := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(5)), s.Align(s.Center)).Key(strconv.Quote(r.Title))
			kit.Stagger(root, line, i).Children(func() {
				media := func() {
					frame := ui.Box().Style(s.Grow(1), s.Basis(t.Space(50)), s.MinWidth(0), s.AspectRatio(16.0/10), s.Radius(t.Radius*1.5), s.Overflow(s.Clip), s.Background(s.Palette.
						SurfaceHover))
					kit.Lift(frame).Children(func() { ui.Image(r.Media).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
				}
				if i%2 == 1 {
					media()
				}
				ui.Column().Style(s.Grow(1), s.Basis(t.Space(50)), s.MinWidth(0), s.Gap(t.Space(2))).Children(func() {
					if r.Eyebrow != "" {
						ui.Text(r.Eyebrow).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					}
					ui.Text(r.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.Width(s.Fill))
					kit.Muted(r.Text).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.Wrap(true))
					for _, p := range r.Points {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							glyph("check", 14).Style(s.TextColor(s.Palette.Success))
							ui.Text(p).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
						})
					}
				})
				if i%2 == 0 {
					media()
				}
			})
		}
	})
	return root
}
