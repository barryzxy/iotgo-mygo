package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Suggestion 是一条提示词 chip。
type Suggestion struct {
	Text, Icon string
}

// Suggestions are prompt chips; a tap fills the box.
func Suggestions(label string, prompts []Suggestion, draft *string) ui.Element {
	c := ui.Current()
	if label == "" || len(prompts) == 0 || draft == nil {
		panic(fmt.Sprintf("agent: Suggestions %q needs a label, prompts and a draft", label))
	}
	seen := map[string]bool{}
	for _, p := range prompts {
		if p.Text == "" || p.Icon == "" || seen[p.Text] {
			panic(fmt.Sprintf("agent: Suggestions %q prompts need unique text and an icon", label))
		}
		seen[p.Text] = true
	}
	t := ui.Untrack(c.Theme)
	// 草稿映成信号：勾选、描边与底色都现问它，点哪条亮哪条，宿主从别处换了草稿
	// 也跟得上。视图只装配一轮，把 *draft == p.Text 抄成常量的话这三处一起冻住，
	// 底色那条补间连目标都不再变（探针实测被巡检报成 never run again）。
	draftSig := kit.MirrorPtr(draft)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		for i, p := range prompts {
			on := func() bool { return draftSig.Get() == p.Text }
			b := kit.Press(ui.ButtonBase().Label(p.Text).Key(p.Text).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.MaxWidth(s.Percent(100))).Checked(on))
			bHot := wireHover(b)
			kit.Lift(b)
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on() || bHot.Get())) }, ui.Snappy).Get))
			// Palette tokens mix as black: resolve the accent before the wash mixes it.
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.Resolve(s.Palette.Accent).Alpha(0.08), unit(on())) }, ui.Snappy).Get))
			kit.Arrive(b, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond)
			b.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must(p.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
					ui.Text(p.Text).Style(s.FontSize(t.Rem(0.9)), s.NoShrink(true), s.MaxWidth(t.Space(44)))
				})
			})
			text := p.Text
			b.OnClick(func() {
				if draftSig.Peek() != text {
					// 写信号就够：镜像负责把它落回 *draft，别处再写 draft 也由镜像读回来。
					draftSig.Set(text)
					// 只通知宿主它改过值（1.0 的 SetChanged 不重跑子树），
					// 界面这边靠 draftSig 每帧读数自己跟上。
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("Suggestions", "filled", "index", i)
				}
			})
		}
	})
}
