package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card 是标题、正文与 Lucide 图标。
type Card struct{ Title, Text, Icon string }

// CardList 堆叠卡片，悬停时抬起。
func CardList(label string, cards []Card, chosen *int) ui.Element {
	c := ui.Current()
	if label == "" || len(cards) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(cards) {
		panic(fmt.Sprintf("data: CardList %q needs cards and a choice or -1", label))
	}
	for _, card := range cards {
		if card.Title == "" {
			panic(fmt.Sprintf("data: CardList %q cards need titles", label))
		}
		icon.Must(card.Icon)
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleList).Label(label)
	// 选中态镜像成信号：视图只装配一轮，*chosen 的快照把每一张卡冻在装配那一眼——
	// 点了不亮、点别的也不灭，无障碍树的 Checked 与边框色都停在旧值。
	chosenSig := host(chosen)
	root.Children(func() {
		for i, card := range cards {
			b := kit.Press(ui.ButtonBase().Label(card.Title).Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
				Background)).Checked(func() bool { return i == chosenSig.Get() })).Key(i)
			bHot := kit.
				Hover(b)

			// 抬起作为动画值交给绘制；视图只建一次，
			// 此处读高度会冻在装配值。
			b.Style(ui.LivePose(ui.AnimatedPose{Y: ui.AnimateTo(func() float32 { return -t.Space(1) * unit(bHot.Get()) }, ui.Snappy)})).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}), s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(i == chosenSig.Get())) }, ui.Snappy).Get))
			kit.Arrive(b, s.Transform{Y: t.Space(3)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Box().Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
					ui.Icon(icon.Must(card.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
					ui.Text(card.Title).Style(s.FontWeight(s.Bold))
					if card.Text != "" {
						kit.Muted(card.Text)
					}
				})
			})
			b.OnClick(func() {
				// 写镜像而不是写指针：值顺着 host 的 Watch 落回宿主的 *chosen，两边始终同一个数。
				chosenSig.Set(i)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("CardList", "chose", "index", i)
			})
		}
	})
	return root
}
