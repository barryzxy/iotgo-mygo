package chat

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatEmpty is an empty chat with a wave.
func ChatEmpty(title, text, action string) (root, act ui.Element) {
	c := ui.Current()
	if title == "" || action == "" {
		panic(fmt.Sprintf("chat: ChatEmpty %q needs a title and an action", title))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8))).Role(ui.RoleGroup).Label(title)
	root.Children(func() {
		hand := ui.Icon(icon.Must("hand")).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.TextColor(s.Palette.Accent))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		ph := float64(hand.Loop("wave", 1600*time.Millisecond, ui.Linear))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		hand.Style(s.Rotate(14 * float32(math.Sin(2*math.Pi*ph))))
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		if text != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(text).Style(s.FontSize(t.Rem(0.9)))
		}
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		act = kit.Press(ui.ButtonBase().Label(action).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(999)))
		act.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(act.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).Style(s.Margin(t.Space(2), 0, 0, 0)).
			Children(func() { ui.Text(action).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
	})
	act.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("ChatEmpty", "acted")
	})
	return root, act
}
