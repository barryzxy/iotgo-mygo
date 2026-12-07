package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RemovableTag is a tag whose cross collapses it out.
func RemovableTag(text string, visible *bool) ui.Element {
	c := ui.Current()
	if visible == nil {
		panic("display: RemovableTag needs visibility")
	}
	t := c.Theme()
	spring := ui.Snappy
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: spring, Size: true}))
	return root.Children(func() {
		if !*visible {
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		row := ui.Row().Key("tag").Style(s.Gap(t.Space(1)), s.Padding(theme.InsetChip.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
			Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border)).Transition(ui.ElementTransition{Exit: &ui.Motion{}})
		row.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.FontSize(t.Rem(0.85)))
			close := ui.ButtonBase().Label("Remove " + text).Style(s.TextColor(s.Palette.TextMuted))
			kit.Press(close).Children(func() { ui.Text("×") })
			kit.Click(close, sound.Delete, func() {
				*visible = false
				root.SetChanged()
				kit.Log("RemovableTag", "removed")
			})
		})
	})
}
