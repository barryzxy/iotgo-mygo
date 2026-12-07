package learn

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Award is who completed what, when, and who signs it.
type Award struct {
	Name, Course, Issuer, Signer, ID string
	Date                             time.Time
}

// CertificateOptions word the certificate; Date is a time layout.
type CertificateOptions struct{ Title, Awarded, For, Date, Signed, Number string }

// Certificate shows a completion certificate with a seal.
func Certificate(a Award, o CertificateOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(a.Name) == "" || strings.TrimSpace(a.Course) == "" || strings.TrimSpace(a.Issuer) == "" || a.Date.IsZero() {
		panic(fmt.Sprintf("learn: Certificate %q needs a name, course, issuer and date", a.Course))
	}
	def(&o.Title, "Certificate of completion")
	def(&o.Awarded, "This certifies that")
	def(&o.For, "has completed")
	def(&o.Date, "January 2, 2006")
	def(&o.Signed, "Signed")
	def(&o.Number, "No. %s")
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Padding(t.Space(2))).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(s.Palette.Warning.Alpha(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.04)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		frame := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(5), t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Warning.Alpha(0.5)), s.Background(s.Palette.
			Warning.Alpha(0.04)))
		frame.Children(func() {
			// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			seal := ui.Box().Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Warning.Alpha(0.16)), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
				Warning.Alpha(0.6)), s.TextColor(s.Palette.
				Warning))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(seal, s.Transform{Scale: 0.4, Rotate: -45}, 200*time.Millisecond).Children(func() { glyph("award", 28) })
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(t.Warning.Mix(t.Text, 0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(strings.ToUpper(o.Title)).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(t.Warning.Mix(t.Text, 0.4)), s.Width(s.Fill), s.TextAlign(s.Center))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Awarded).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			name := ui.Text(a.Name).Style(s.Font("serif"), s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(name, s.Transform{Y: t.Space(1.5)}, 350*time.Millisecond)
			// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Space(24)), s.Height(1), s.Background(s.Palette.Warning.Alpha(0.5)))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.For).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(a.Course).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
			// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.End), s.Padding(t.Space(3), 0, 0, 0)).Children(func() {
				side := func(top, under string) {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(top).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(under).Style(s.FontSize(t.Rem(0.66)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					})
				}
				side(a.Date.Format(o.Date), a.Issuer)
				if a.Signer != "" {
					side(a.Signer, o.Signed)
				}
			})
			if a.ID != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Number, a.ID)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.62)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
			}
		})
	})
	return root
}
