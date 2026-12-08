package marketing

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Metric is one headline result.
type Metric struct{ Value, Label string }

// Case is a customer story; nil Cover hides the band.
type Case struct {
	Company, Icon, Quote, Name, Role string
	Photo, Cover                     *ui.Bitmap
	Metrics                          []Metric
}

// CaseStudyOptions word the card; Read labels the action.
type CaseStudyOptions struct{ Read string }

// CaseStudy is a customer story card; cue Tap.
func CaseStudy(cs Case, o CaseStudyOptions) (root, read ui.Element) {
	c := ui.Current()
	def(&o.Read, "Read the story")
	if strings.TrimSpace(cs.Company) == "" || strings.TrimSpace(cs.Icon) == "" || strings.TrimSpace(cs.Quote) == "" ||
		strings.TrimSpace(cs.Name) == "" || len(cs.Metrics) == 0 || len(cs.Metrics) > 4 {
		panic(fmt.Sprintf("marketing: CaseStudy %q needs an icon, a quote, a name and 1 to 4 metrics", cs.Company))
	}
	for _, m := range cs.Metrics {
		if strings.TrimSpace(m.Value) == "" || strings.TrimSpace(m.Label) == "" {
			panic(fmt.Sprintf("marketing: CaseStudy %q metric needs a value and a label", cs.Company))
		}
	}
	t := c.Theme()
	root = card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		if cs.Cover != nil {
			band := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(2.4), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover))
			band.Children(func() {
				img := ui.Image(cs.Cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				// The zoom is made once and read at paint time, so the
				// band settles without rebuilding the image's style.
				z := ui.Keyframes([]ui.Keyframe{{Value: 1.08}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				img.Style(s.ScaleX(func() float32 { return z.Get() }), s.ScaleY(func() float32 { return z.Get() }))
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(t.Space(5))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				tile(cs.Icon, s.Palette.Accent, t.Space(9))
				ui.Text(cs.Company).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
			stats := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
			stats.Children(func() {
				for i, m := range cs.Metrics {
					cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(0, 0, 0, t.Space(3)), s.BorderColor(s.Palette.
						Accent.Alpha(0.5)), s.BorderWidth(0, 0, 0, t.Space(0.5)))
					kit.Stagger(stats, cell, i).Children(func() {
						ui.Text(m.Value).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						kit.Muted(m.Label).Style(s.FontSize(t.Rem(0.74)), s.Width(s.Fill), s.Wrap(true))
					})
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				glyph("quote", 18).Style(s.TextColor(s.Palette.Accent.Alpha(0.6)))
				ui.Text(cs.Quote).Style(s.FontSize(t.Rem(0.9)), s.Grow(1), s.MinWidth(0))
			})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					avatar(cs.Name, cs.Photo, 9)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						ui.Text(cs.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						if cs.Role != "" {
							kit.Muted(cs.Role).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						}
					})
				})
				read = action(o.Read, "arrow-right", false, t.Space(60)).Key("read")
			})
		}).Key("body")
	})
	read.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("CaseStudy", "read")
	})
	return root, read
}
