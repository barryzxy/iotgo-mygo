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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8))).Role(ui.RoleGroup).Label(title)
	root.Children(func() {
		hand := ui.Icon(icon.Must("hand")).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.TextColor(s.Palette.Accent))
		// 招手是建件时造一次的循环，转动读它的进度。
		wave := ui.Loop(1600*time.Millisecond, ui.Linear)
		hand.Style(s.Rotate(func() float32 { return 14 * float32(math.Sin(2*math.Pi*float64(wave.Get()))) }))
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		if text != "" {
			kit.Muted(text).Style(s.FontSize(t.Rem(0.9)))
		}
		act = kit.Press(ui.ButtonBase().Label(action).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(999)))
		aHot := wireHover(act)
		act.Style(s.Background(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(aHot.Get())) })).Style(s.TextColor(s.Palette.AccentText)).Style(s.Margin(t.Space(2), 0, 0, 0)).
			Children(func() { ui.Text(action).Style(s.FontWeight(s.Bold), s.SingleLine(true)) })
	})
	act.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("ChatEmpty", "acted")
	})
	return root, act
}
