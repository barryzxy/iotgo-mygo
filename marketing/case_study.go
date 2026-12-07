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
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				z := img.Keyframes("zoom", []ui.Keyframe{{Value: 1.08}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				img.Scale(z, z)
			})
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("body")
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(t.Space(5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				tile(cs.Icon, s.Palette.Accent, t.Space(9))
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(cs.Company).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			stats := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
			stats.Children(func() {
				for i, m := range cs.Metrics {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .BorderWidth(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .BorderColor(s.Palette.Accent.Alpha(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(0, 0, 0, t.Space(3)), s.BorderColor(s.Palette.
						Accent.Alpha(0.5)), s.BorderWidth(0, 0, 0, t.Space(0.5)))
					kit.Stagger(stats, cell, i).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(m.Value).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(m.Label).Style(s.FontSize(t.Rem(0.74)), s.Width(s.Fill), s.Wrap(true))
					})
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .TextColor(s.Palette.Accent.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				glyph("quote", 18).Style(s.TextColor(s.Palette.Accent.Alpha(0.6)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(cs.Quote).Style(s.FontSize(t.Rem(0.9)), s.Grow(1), s.MinWidth(0))
			})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					avatar(cs.Name, cs.Photo, 9)
					// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(cs.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						if cs.Role != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(cs.Role).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						}
					})
				})
				c.Key("read")
				read = action(o.Read, "arrow-right", false, t.Space(60))
			})
		})
	})
	if read.Clicked() {
		sound.Play(sound.Tap)
		kit.Log("CaseStudy", "read")
	}
	return root, read
}
