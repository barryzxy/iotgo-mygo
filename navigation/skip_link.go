package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// SkipLink opens while focused and moves focus to target.
func SkipLink(label string, target *ui.Handle) (link ui.Element) {
	c := ui.Current()
	if label == "" || target == nil {
		panic(fmt.Sprintf("navigation: SkipLink %q needs a label and a target", label))
	}
	t := c.Theme()
	// In flow: Tab reaches absolute elements last.
	bar := ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip))
	bar.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		link = kit.Press(ui.ButtonBase().Label(label).Style(s.Height(t.Space(9)), s.Margin(t.Space(1)), s.Padding(0, t.Space(3)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
			Accent), s.TextColor(s.Palette.
			AccentText)))
		link.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
		kit.Click(link, sound.Tap, func() {
			target.Focus()
			kit.Log("SkipLink", "jumped")
		})
	})
	k := link.AnimateTo("open", unit(link.Focused()), ui.Snappy)
	link.Style(ui.LiveOpacity(k))
	// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
	bar.Style(s.Height(k * t.Space(11)))
	return link
}
