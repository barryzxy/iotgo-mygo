package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkipLink opens while focused and moves focus to target.
//
// In 1.0 the focus target is a *ui.Element the caller keeps via .Ref, and the
// reveal is driven by an OnFocus signal feeding an animated opacity/height, so
// the link stays collapsed (zero height) until Tab reaches it.
func SkipLink(label string, target *ui.Element) (link ui.Element) {
	c := ui.Current()
	if label == "" || target == nil {
		panic(fmt.Sprintf("navigation: SkipLink %q needs a label and a target", label))
	}
	t := c.Theme()
	// In flow: Tab reaches absolute elements last.
	bar := ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip))
	focused := ui.NewSignal(false)
	bar.Children(func() {
		link = kit.Press(ui.ButtonBase().Label(label).Style(s.Height(t.Space(9)), s.Margin(t.Space(1)), s.Padding(0, t.Space(3)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
			Accent), s.TextColor(s.Palette.
			AccentText)))
		link.OnFocus(focused.Set)
		link.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
		kit.Click(link, sound.Tap, func() {
			if (*target).Valid() {
				(*target).Focus()
			}
			kit.Log("SkipLink", "jumped")
		})
	})
	k := ui.AnimateTo(func() float32 { return unit(focused.Get()) }, ui.Snappy)
	link.Style(ui.LiveOpacity(k))
	bar.Style(s.Height(func() float32 { return k.Get() * t.Space(11) }))
	return link
}
