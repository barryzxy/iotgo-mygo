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

// Capability 是one thing an agent can do。
type Capability struct {
	Icon, Title, Text string
}

// AgentWelcomeOptions 文案化subtitle。
type AgentWelcomeOptions struct {
	Subtitle string
}

// AgentWelcome greets with starter prompts and capabilities; rises in.
func AgentWelcome(greeting string, prompts []Suggestion, capabilities []Capability, chosen *int, o AgentWelcomeOptions) ui.Element {
	c := ui.Current()
	if greeting == "" || len(prompts) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(prompts) {
		panic(fmt.Sprintf("agent: AgentWelcome %q needs a greeting, prompts and a choice or -1", greeting))
	}
	seen := map[string]bool{}
	for _, p := range prompts {
		if p.Text == "" || p.Icon == "" || seen[p.Text] {
			panic(fmt.Sprintf("agent: AgentWelcome %q prompts need unique text and an icon", greeting))
		}
		seen[p.Text] = true
	}
	titles := map[string]bool{}
	for _, k := range capabilities {
		if k.Icon == "" || k.Title == "" || titles[k.Title] {
			panic(fmt.Sprintf("agent: AgentWelcome %q capabilities need unique titles and icons", greeting))
		}
		titles[k.Title] = true
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(5)), s.Align(s.Center), s.Padding(t.Space(6), t.Space(4))).Role(ui.RoleGroup).Label(greeting)
	// 入场交给 Arrive：建件即播，不必再用 Effect 把 show 推成真、重建一轮。
	return root.Children(func() {
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(5)), s.Align(s.Center))
		kit.Arrive(body, s.Transform{Y: t.Space(4)}, 0)
		body.Children(func() {
			ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).
					Children(func() {
						ui.Icon(icon.Must("sparkles")).Style(s.Width(t.Space(7)), s.Height(t.Space(7)))
					})
				ui.Text(greeting).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.4)), s.Align(s.Center), s.Justify(s.Center))
				if o.Subtitle != "" {
					kit.Muted(o.Subtitle).Style(s.Align(s.Center), s.Justify(s.Center), s.Wrap(true))
				}
			})
			if len(capabilities) > 0 {
				ui.Box().Style(s.Columns(s.Repeat(len(capabilities), s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
					for i, k := range capabilities {
						card := ui.Column().Style(s.MinWidth(0), s.Gap(t.Space(1)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface)).Key(k.Title)
						kit.Arrive(card, s.Transform{Y: t.Space(2)}, 150*time.Millisecond+time.Duration(i)*60*time.Millisecond)
						card.Children(func() {
							tile(k.Icon, s.Palette.Accent, t.Space(7))
							ui.Text(k.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)))
							if k.Text != "" {
								kit.Muted(k.Text).Style(s.FontSize(t.Rem(0.8)), s.Wrap(true))
							}
						})
					}
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Justify(s.Center)).FocusGroup(ui.Horizontal).Children(func() {
				// 选中读的是宿主的 *chosen：视图只装配一轮，`on := i == *chosen` 的快照会把它冻在
				// 装配那一眼——点了不亮、点别的也不灭，无障碍树的 Checked 与两路补间都停在旧值。
				// extGen 把指针的变更落成代号，读数里先问一句，补间才跟得上（同包的 approval、
				// reasoning 那几个件就是这么接的）。
				cgen := extGen(func() int { return *chosen })
				for i, p := range prompts {
					// 选中包成读数：每一路补间都先问一句 cgen，指针变了才走得到它们。
					on := func() bool { _ = cgen.Get(); return i == *chosen }
					b := kit.Press(ui.ButtonBase().Label(p.Text).Style(s.MaxWidth(s.Percent(100)), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(on))
					bHot := wireHover(b)
					kit.Lift(b)
					kit.Arrive(b, s.Transform{Y: t.Space(2)}, 300*time.Millisecond+time.Duration(i)*50*time.Millisecond)
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
						// 先把悬停读进来再判选中：`on() || bHot.Get()` 会在选中那颗上短路，
						// 那一趟只读到 cgen，悬停这一路从此不再参与；先取局部就两个都跟得上。
						hover := bHot.Get()
						return t.Border.Mix(t.Accent, unit(on() || hover))
					}, ui.Snappy).Get))
					// Palette tokens mix as black: resolve the accent before the wash mixes it.
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.Resolve(s.Palette.Accent).Alpha(0.08), unit(on())) }, ui.Snappy).Get))
					b.Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Icon(icon.Must(p.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
							ui.Text(p.Text).Style(s.FontSize(t.Rem(0.9)), s.NoShrink(true), s.MaxWidth(t.Space(44)))
						})
					})
					b.OnClick(func() {
						if !on() {
							*chosen = i
							root.SetChanged()
							sound.Play(sound.Tap)
							kit.Log("AgentWelcome", "picked", "index", i)
						}
					})
				}
			})
		})
	})
}
