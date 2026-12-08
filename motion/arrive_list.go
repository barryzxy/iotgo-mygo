package motion

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArriveList slides new items in; the rest make room.
func ArriveList(read func() []string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)))
	arrive := listArrive(t)
	// 谁是新来的要跨变化比一下，比的对象就是 WatchFunc 递来的上一版；首轮没有上一版，
	// prev 是零值，跳过，免得把整份名单当成刚到的。
	open := true
	ui.WatchFunc(read, func(now, was []string) {
		if open {
			open = false
			return
		}
		prevSet := set(was)
		fresh := 0
		for _, item := range now {
			if !prevSet[item] {
				fresh++
			}
		}
		if fresh > 0 {
			sound.Play(sound.Notify)
			kit.Log("ArriveList", "arrived", "count", fresh)
		}
	}, slices.Equal[[]string])
	return root.Children(func() {
		ui.For(read, func(s string) string { return s }, func(item string) {
			ui.Box().Style(s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), arrive).
				Children(func() { ui.Text(item) }).Key(item)
		})
	})
}
