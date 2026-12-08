package agent

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Citation is a numbered chip opening a source.
func Citation(n int, src Source) ui.Element {
	c := ui.Current()
	if n < 1 {
		panic(fmt.Sprintf("agent: Citation %d needs a number from 1", n))
	}
	validSource("Citation", src)
	t := ui.Untrack(c.Theme)
	name := strconv.Itoa(n)
	root := kit.Press(ui.ButtonBase().Label(name+" "+src.Title).Tooltip(src.Title+" · "+src.Host).Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Justify(s.Center), s.MinWidth(t.Space(5)), s.Padding(t.Space(0.25), t.Space(1.25)), s.Radius(999)))
	rootHot := wireHover(root)
	// Palette tokens mix as black: resolve the accent before the wash mixes it.
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Resolve(s.Palette.Accent).Alpha(0.12).Mix(t.Accent, unit(rootHot.Get())) }, ui.Snappy).Get))
	root.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentText, unit(rootHot.Get())) }, ui.Snappy).Get))
	kit.Lift(root)
	root.Children(func() {
		ui.Text(name).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
	})
	root.OnClick(func() {
		if ui.SafeToOpen(src.URL) {
			c.OpenURL(src.URL)
		}
		root.SetChanged()
		sound.Play(sound.Open)
		kit.Log("Citation", "opened", "index", n)
	})
	return root
}
