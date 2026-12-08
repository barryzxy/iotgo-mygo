package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RemovableTag is a tag whose cross collapses it out.
func RemovableTag(text string, visible func() bool, onRemove func()) ui.Element {
	c := ui.Current()
	if visible == nil || onRemove == nil {
		panic("display: RemovableTag needs visibility")
	}
	t := ui.Untrack(c.Theme)
	spring := ui.Snappy
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Overflow(s.Clip), ui.Animate(&ui.Transition{Animation: spring, Size: true}))
	return root.Children(func() {
		ui.Show(visible, func() {
			row := ui.Row().Key("tag").Style(s.Gap(t.Space(1)), s.Padding(theme.InsetChip.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
				Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}), s.Exit(s.Scale(0)))
			row.Children(func() {
				ui.Text(text).Style(s.FontSize(t.Rem(0.85)))
				close := ui.ButtonBase().Label("Remove " + text).Style(s.TextColor(s.Palette.TextMuted))
				kit.Press(close).Children(func() { ui.Text("×") })
				kit.Click(close, sound.Delete, func() {
					onRemove()
					kit.Log("RemovableTag", "removed")
				})
			})
		})
	})
}
