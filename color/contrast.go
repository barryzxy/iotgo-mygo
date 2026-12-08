package color

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContrastOptions tune a Contrast.
type ContrastOptions struct {
	// Sample is shown text; AA and AAA name marks.
	Sample, AA, AAA string
	// Pass and Fail tell assistive technology each result.
	Pass, Fail string
}

// Contrast shows fg on bg, its ratio and marks.
func Contrast(fg, bg style.Color, o ContrastOptions) ui.Element {
	c := ui.Current()
	def(&o.Sample, "Aa")
	def(&o.AA, "AA")
	def(&o.AAA, "AAA")
	def(&o.Pass, "passes")
	def(&o.Fail, "fails")
	t := ui.Untrack(c.Theme)
	r := ratio(fg.Over(bg), bg)
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(3)), style.Align(style.Center))
	return root.Children(func() {
		// 两色是传进来的定值：静态底色与字色就够，不再走动画色。
		ui.Box().Style(style.Width(t.Space(20)), style.Height(t.Space(14)), style.Align(style.Center),
			style.Justify(style.Center), style.Radius(t.Radius), style.BorderWidth(1),
			style.BorderColor(style.Palette.Border), style.Background(bg)).Children(func() {
			ui.Text(o.Sample).Style(style.FontSize(t.Rem(1.75)), style.FontWeight(style.Bold), style.TextColor(fg))
		})
		ui.Column().Style(style.Gap(t.Space(1.5))).Children(func() {
			kit.Numeric(fmt.Sprintf("%.2f:1", r)).Style(style.FontSize(t.Rem(1.25)), style.FontWeight(style.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
			ui.Row().Style(style.Gap(t.Space(2))).Children(func() {
				mark(o.AA, r >= 4.5, o)
				mark(o.AAA, r >= 7, o)
			})
		})
	})
}

// mark is a pass or fail pill.
func mark(name string, pass bool, o ContrastOptions) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	tint, glyph, word := style.Palette.Danger, "x", o.Fail
	if pass {
		tint, glyph, word = style.Palette.Success, "check", o.Pass
	}
	m := ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(0.5), t.Space(2)),
		style.Radius(999), style.TextColor(style.Palette.AccentText), style.Background(tint)).
		Role(ui.RoleText).Label(name + " " + word)
	m.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		ui.Text(name).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold))
	})
}
