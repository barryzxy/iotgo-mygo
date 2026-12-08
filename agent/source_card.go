package agent

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SourceCard shows a title, host and snippet; lifts on hover.
func SourceCard(n int, src Source) ui.Element {
	c := ui.Current()
	if n < 1 {
		panic(fmt.Sprintf("agent: SourceCard %d needs a number from 1", n))
	}
	validSource("SourceCard", src)
	t := ui.Untrack(c.Theme)
	root := kit.Press(ui.ButtonBase().Label(src.Title).Role(ui.RoleLink).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.MinWidth(0), s.Align(s.Stretch), s.Gap(t.Space(1.5)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)})))
	rootHot := wireHover(root)
	kit.Lift(root)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(rootHot.Get())) }, ui.Snappy).Get))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			hostTile(src.Host)
			kit.Muted(src.Host).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.SingleLine(true))
			kit.Numeric(strconv.Itoa(n)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Padding(0, t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)))
		})
		ui.Text(src.Title).Style(s.FontWeight(s.Bold))
		if src.Snippet != "" {
			kit.Muted(src.Snippet).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true))
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.Accent)).Children(func() {
			ui.Icon(icon.Must("external-link")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(src.URL).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
	})
	root.OnClick(func() {
		if ui.SafeToOpen(src.URL) {
			c.OpenURL(src.URL)
		}
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("SourceCard", "opened", "index", n)
	})
	return root
}
