package button

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CounterButton increments a rolling count badge.
func CounterButton(label string, count *int) ui.Element {
	c := ui.Current()
	if count == nil || *count < 0 {
		panic("button: CounterButton needs a non-negative count")
	}
	t := ui.Untrack(c.Theme)
	// 数字要读镜像而非装配快照；SetChanged 只通知宿主，不会重建这颗计数徽章。
	value := kit.MirrorPtr(count)
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	root.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		kit.Numeric(func() string { return strconv.Itoa(value.Get()) }).Style(s.Padding(t.Space(0.5), t.Space(1)), s.Radius(999), s.Background(theme.AccentSoft()))
	})
	root.OnClick(func() {
		(*count)++
		value.Set(*count)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("CounterButton", "incremented", "count", *count)
	})
	return root
}
