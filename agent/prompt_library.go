package agent

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SavedPrompt 是提示词库里存好的一条。
type SavedPrompt struct {
	Title, Body, Tag string
}

// PromptLibraryOptions tune a PromptLibrary.
type PromptLibraryOptions struct {
	Placeholder, Empty string
}

// PromptLibrary searches saved prompts; a click selects one.
func PromptLibrary(label string, prompts []SavedPrompt, query *string, chosen *int, o PromptLibraryOptions) (root, field ui.Element) {
	c := ui.Current()
	if label == "" || len(prompts) == 0 || query == nil || chosen == nil || *chosen < -1 || *chosen >= len(prompts) {
		panic(fmt.Sprintf("agent: PromptLibrary %q needs a label, prompts, a query and a choice or -1", label))
	}
	seen := map[string]bool{}
	for _, p := range prompts {
		if p.Title == "" || p.Body == "" || seen[p.Title] {
			panic(fmt.Sprintf("agent: PromptLibrary %q prompts need unique titles and a body", label))
		}
		seen[p.Title] = true
	}
	def(&o.Placeholder, "Search prompts")
	def(&o.Empty, "No prompts match")
	t := ui.Untrack(c.Theme)
	qsig := ui.NewSignal(*query)
	ui.Watch(qsig.Get, func(_, _ string) { *query = qsig.Get() })
	onFrame(func() string { return *query }, func(v, _ string) {
		if v != qsig.Get() {
			qsig.Set(v)
		}
	})
	gen := listGen()
	// 选中项映成信号：岛的重建键与勾选、底色都只读它。裸读 *chosen 在重建键里算是一次
	// 未跟踪读数，所以探针实测过：宿主从别处把 chosen 换成另一条，界面仍亮着原先那条。
	chosenSig := kit.MirrorPtr(chosen)
	picked := ""
	if *chosen >= 0 && *chosen < len(prompts) {
		picked = prompts[*chosen].Title
	}
	onFrame(func() string { return savedPromptsKey(prompts) }, func(_, _ string) {
		if picked == "" {
			return
		}
		for i, p := range prompts {
			if p.Title == picked {
				if i != chosenSig.Peek() {
					chosenSig.Set(i)
				}
				return
			}
		}
	})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		field = searchField(qsig, o.Placeholder)
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
			ui.DynamicOn(func() string { return qsig.Get() + fmt.Sprint(gen.Get()) + fmt.Sprint(chosenSig.Get()) }, func(string) {
				q := strings.ToLower(strings.TrimSpace(qsig.Peek()))
				var hits []int
				for i, p := range prompts {
					hay := strings.ToLower(p.Title + "\n" + p.Body + "\n" + p.Tag)
					if q == "" || strings.Contains(hay, q) {
						hits = append(hits, i)
					}
				}
				if len(hits) == 0 {
					empty := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(6)))
					kit.Arrive(empty, s.Transform{}, 0).Children(func() {
						ui.Icon(icon.Must("search-x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
						kit.Muted(o.Empty)
					})
					return
				}
				for n, i := range hits {
					p := prompts[i]
					on := func() bool { return i == chosenSig.Get() }
					b := kit.Press(ui.ButtonBase().Label(p.Title).Key(p.Title).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Align(s.Start), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Checked(on))
					bHot := wireHover(b)
					kit.Arrive(b, s.Transform{Y: t.Space(1)}, time.Duration(n)*25*time.Millisecond)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						bg := s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
						if on() {
							bg = s.Palette.Accent.Alpha(0.1)
						}
						return bg
					}, ui.Snappy).Get)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Icon(icon.Must("message-square-text")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
							ui.Text(p.Title).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
							if p.Tag != "" {
								tag(p.Tag)
							}
						})
						kit.Muted(p.Body).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
					})
					idx := i
					pick := func() {
						if chosenSig.Peek() != idx {
							picked = p.Title
							// 写镜像就行：它落回 *chosen，重建键变了岛自己重来。
							chosenSig.Set(idx)
							bumpList(gen)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("PromptLibrary", "selected", "index", idx)
						}
					}
					b.OnClick(pick)
					b.OnPress(func(down bool) {
						if down {
							pick()
						}
					})
				}
			})
		})
	})
	return root, field
}
