package agent

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArtifactKind picks an artifact's glyph.
type ArtifactKind uint8

// Artifact kinds.
const (
	Document ArtifactKind = iota
	Code
	Image
	Sheet
	Web
)

var artifactGlyphs = [...]string{"file-text", "file-code", "file-image", "file-spreadsheet", "globe"}

// ArtifactOptions name the open button.
type ArtifactOptions struct {
	Open string
}

// Artifact is a card of a generated file with open.
func Artifact(name string, kind ArtifactKind, meta string, o ArtifactOptions) (root, open ui.Element) {
	c := ui.Current()
	if name == "" || kind > Web {
		panic(fmt.Sprintf("agent: Artifact %q needs a name and a known kind", name))
	}
	def(&o.Open, "Open")
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(style.Width(style.Fill), style.Overflow(style.Clip)).Role(ui.RoleGroup).Label(name)
	rootHot := wireHover(root)
	kit.Lift(root)
	root.Children(func() {
		preview := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(20)), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Accent.Alpha(0.06)))
		preview.Children(func() {
			ic := ui.Icon(icon.Must(artifactGlyphs[kind])).Style(style.Width(t.Space(10)), style.Height(t.Space(10))).Style(style.TextColor(style.Palette.Accent))
			s := ui.AnimateTo(func() float32 { return 1 + 0.08*unit(rootHot.Get()) }, ui.Snappy)
			ic.Style(style.ScaleX(func() float32 { return s.Get() }), style.ScaleY(func() float32 { return s.Get() }))
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center), style.Padding(t.Space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(style.FontWeight(style.Bold), style.SingleLine(true))
				if meta != "" {
					kit.Muted(meta).Style(style.FontSize(t.Rem(0.8)), style.SingleLine(true))
				}
			})
			open = kit.Press(ui.ButtonBase().Label(o.Open).Style(style.Direction(style.Horizontal), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)))
			openHot := wireHover(open)
			open.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(openHot.Get())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText)).
				Children(func() {
					ui.Text(o.Open).Style(style.FontWeight(style.Bold), style.NoShrink(true))
					ui.Icon(icon.Must("arrow-up-right")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
				})
		})
	})
	kit.Click(open, sound.Open, func() {
		root.SetChanged()
		kit.Log("Artifact", "opened", "kind", kind)
	})
	return root, open
}
