package navigation

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommanderOptions 调整 Commander。
type CommanderOptions struct {
	// Empty 在无命令匹配时显示。
	Empty string
}

// Commander 是可搜命令列表；高亮会滑动。
func Commander(label string, commands []string, chosen *int, o CommanderOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(commands) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(commands) {
		panic(fmt.Sprintf("navigation: Commander %q needs commands and a choice or -1", label))
	}
	def(&o.Empty, "No matches")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(t.Space(80)), s.Gap(t.Space(1)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: kit.Shade(0.12)}))
	query := ui.NewSignal("")
	hi := ui.NewSignal(0)
	id := root.ID()
	// current 存着上一次重画时的匹配项，好让搜索框的快捷键与提交在视图
	// 只跑一趟之后仍然能作用在它们上。
	var current []int
	choose := func(i int) {
		*chosen = i
		sound.Play(sound.Select)
		kit.Log("Commander", "chose", "index", i)
	}
	return root.Children(func() {
		field := ui.SearchField(query)
		field.Label(label).Style(s.Width(s.Fill))
		field.OnChange(func() { hi.Set(0) })
		field.OnSubmit(func() {
			if len(current) > 0 {
				choose(current[hi.Peek()])
			}
		})
		field.OnShortcut(0, ui.KeyDown, func() { hi.Set(min(hi.Peek()+1, len(current)-1)) })
		field.OnShortcut(0, ui.KeyUp, func() { hi.Set(max(hi.Peek()-1, 0)) })
		// 行随查询与高亮变化：本块在二者
		// 移动时重跑，强调色经 root 的 match 在行间滑动。
		ui.Dynamic(func() {
			q := strings.ToLower(strings.TrimSpace(query.Get()))
			current = current[:0]
			for i, cmd := range commands {
				if len(current) < 8 && strings.Contains(strings.ToLower(cmd), q) {
					current = append(current, i)
				}
			}
			at := max(0, min(hi.Get(), len(current)-1))
			if len(current) == 0 {
				kit.Muted(o.Empty).Key("empty").Style(s.Padding(t.Space(2)), kit.Enter)
			}
			for n, i := range current {
				b := ui.ButtonBase().Label(commands[i]).Style(s.Width(s.Fill), s.Radius(t.Radius)).Key(i)
				b.Children(func() {
					stack(n == at, func() ui.Element {
						return ui.Box().Style(s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Style(glide(id))
					}, func() ui.Element {
						return ui.Box().Style(s.Width(s.Fill), s.Padding(theme.InsetBar.Pad())).Children(func() { ui.Text(commands[i]).Style(s.SingleLine(true)) })
					})
				})
				// 仅指针进入才拿高亮。
				b.OnHover(func(in bool) {
					if in {
						hi.Set(n)
					}
				})
				b.OnClick(func() { choose(i) })
			}
		})
	})
}
