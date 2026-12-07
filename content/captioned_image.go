package content

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CaptionedImageOptions credit the image; zero Ratio is 3:2.
type CaptionedImageOptions struct {
	Credit string
	Ratio  float32
}

// CaptionedImage is an image with a caption below.
func CaptionedImage(img *ui.Bitmap, caption string, o CaptionedImageOptions) ui.Element {
	c := ui.Current()
	if o.Ratio == 0 {
		o.Ratio = 1.5
	}
	if img == nil || strings.TrimSpace(caption) == "" || math.IsNaN(float64(o.Ratio)) || o.Ratio < 0.25 || o.Ratio > 4 {
		panic(fmt.Sprintf("content: CaptionedImage %q needs an image, a caption and a ratio of 0.25 to 4", caption))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleImage).Label(caption)
	return root.Children(func() {
		// TODO(mygo 1.0): .AspectRatio(o.Ratio) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.AspectRatio(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		frame := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(o.Ratio), s.Overflow(s.Clip), s.Radius(t.Radius*1.5), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		frame.Children(func() {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Image(img).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)), s.Transform{Scale: 1.06}, 0)
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Children(func() {
			// TODO(mygo 1.0): .Width(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Space(0.5)), s.Height(t.Space(4)), s.NoShrink(true), s.Radius(999), s.Background(s.Palette.Accent))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Arrive(kit.Muted(caption).Style(s.FontSize(t.Rem(0.8)), s.LineHeight(1.5), s.Width(s.Fill), s.Wrap(true)), s.Transform{Y: t.Space(1)}, 150)
				if o.Credit != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Credit).Style(s.FontSize(t.Rem(0.68)), s.TextColor(s.Palette.TextMuted.Alpha(0.8)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
			})
		})
	})
}
