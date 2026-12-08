package chat

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReactionPicker is a row of emoji; it scales in.
func ReactionPicker(label string, emoji []string, chosen *string) ui.Element {
	c := ui.Current()
	if label == "" || len(emoji) == 0 || chosen == nil {
		panic(fmt.Sprintf("chat: ReactionPicker %q needs a label, emoji and a choice", label))
	}
	for _, e := range emoji {
		if e == "" {
			panic(fmt.Sprintf("chat: ReactionPicker %q emoji must not be empty", label))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.12)})).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	kit.Arrive(root, s.Transform{Scale: 0.8}, 0)
	// 选中的那张脸是宿主的字段：镜像成信号，颜色和大小才跟得上。
	picked := host(chosen)
	return root.Children(func() {
		for i, e := range emoji {
			b := kit.Press(ui.ButtonBase().Label(e).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Checked(func() bool { return picked.Get() == e })).Key(i)
			bHot := kit.Hover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if picked.Get() == e {
					return s.Palette.Accent.Alpha(0.15)
				}
				return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
			}, ui.Snappy).Get))
			grow := ui.AnimateTo(func() float32 { return 1 + 0.25*unit(bHot.Get()) }, ui.Bouncy)
			b.Children(func() {
				ui.Text(e).Style(s.FontSize(t.Rem(1.2)), s.ScaleX(grow.Get), s.ScaleY(grow.Get))
			})
			b.OnClick(func() {
				picked.Set(e)
				sound.Play(sound.Select)
				kit.Log("ReactionPicker", "picked", "index", i)
			})
		}
	})
}
