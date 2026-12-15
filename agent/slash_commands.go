package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Command 是斜杠命令表里的一条。
type Command struct {
	Name, Description, Icon string
}

// SlashCommandsOptions 给空列表配文案。
type SlashCommandsOptions struct {
	Empty string
}

// SlashCommands 列出与「/」开头的输入相匹配的命令。
func SlashCommands(label string, commands []Command, query *string, chosen *string, o SlashCommandsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(commands) == 0 || query == nil || chosen == nil {
		panic(fmt.Sprintf("agent: SlashCommands %q needs a label, commands and a choice", label))
	}
	seen := map[string]bool{}
	for _, cmd := range commands {
		if len(cmd.Name) < 2 || cmd.Name[0] != '/' || cmd.Icon == "" || seen[cmd.Name] {
			panic(fmt.Sprintf("agent: SlashCommands %q commands need unique /names and icons", label))
		}
		seen[cmd.Name] = true
	}
	def(&o.Empty, "No matching commands")
	t := ui.Untrack(c.Theme)
	gen := listGen()
	// 选中项映成信号：原先 OnClick 只写 *chosen，而岛只被 *query 轮询驱动，所以探针实测
	// 点完一颗勾选态纹丝不动；底色那条补间又因为读了常量被巡检报成 never run again。
	chosenSig := kit.MirrorPtr(chosen)
	ui.Watch(chosenSig.Get, func(_, _ string) { bumpList(gen) })
	onFrame(func() string { return *query }, func(_, _ string) { bumpList(gen) })
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.12)})).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	return root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			q := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(*query), "/"))
			n := 0
			for _, cmd := range commands {
				if !strings.HasPrefix(strings.ToLower(cmd.Name[1:]), q) {
					continue
				}
				on := func() bool { return cmd.Name == chosenSig.Get() }
				b := kit.Press(ui.ButtonBase().Label(cmd.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				bHot := wireHover(b)
				kit.Arrive(b, s.Transform{Y: t.Space(1)}, time.Duration(n)*25*time.Millisecond)
				n++
				// 选中压过悬停：底色写成绑定，让 AnimateColorTo 自己去读 bHot，而不是建件时取一次。
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					if on() {
						return s.Palette.Accent.Alpha(0.12)
					}
					return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
				}, ui.Snappy).Get)).Children(func() {
					tile(cmd.Icon, s.Palette.Accent, t.Space(7))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(cmd.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.SingleLine(true))
						if cmd.Description != "" {
							kit.Muted(cmd.Description).Style(s.FontSize(t.Rem(0.8)), s.MinWidth(0), s.SingleLine(true))
						}
					})
				})
				name := cmd.Name
				b.OnClick(func() {
					if chosenSig.Peek() != name {
						// 写镜像就行：它落回 *chosen，Watch 再把岛重建。
						chosenSig.Set(name)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("SlashCommands", "selected")
					}
				})
			}
			if n == 0 {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3))).Children(func() {
					ui.Icon(icon.Must("search-x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
					kit.Muted(o.Empty)
				})
			}
		})
	})
}
