package content

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AdmonitionKind is the tone of a callout.
type AdmonitionKind int

// Callout tones.
const (
	Note AdmonitionKind = iota
	Tip
	Warning
	Danger
)

// AdmonitionOptions name the kinds; they title untitled blocks.
type AdmonitionOptions struct{ Kinds [4]string }

// Admonition is a note, tip, warning or danger block.
func Admonition(kind AdmonitionKind, title, text string, o AdmonitionOptions) ui.Element {
	c := ui.Current()
	for i, d := range [4]string{"Note", "Tip", "Warning", "Danger"} {
		def(&o.Kinds[i], d)
	}
	if kind < Note || kind > Danger || strings.TrimSpace(text) == "" {
		panic(fmt.Sprintf("content: Admonition %q needs a known kind and text", title))
	}
	def(&title, o.Kinds[kind])
	t := ui.Untrack(c.Theme)
	ink := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[kind]
	mark := [4]string{"info", "lightbulb", "triangle-alert", "octagon-alert"}[kind]
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.Background(ink.Alpha(0.08)), s.BorderColor(ink), s.Align(s.Start), s.BorderWidth(0, 0, 0, t.Space(1))).Role(ui.RoleGroup).Label(title)
	kit.Arrive(root, s.Transform{X: -t.Space(2)}, 0)
	return root.Children(func() {
		kit.Arrive(glyph(mark, 18).Style(s.TextColor(ink)), s.Transform{Scale: 0.6}, 120)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
			ui.Text(title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(s.Fill))
			ui.Text(text).Style(s.FontSize(t.Rem(0.84)), s.LineHeight(1.55), s.Width(s.Fill))
		})
	})
}
