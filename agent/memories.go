package agent

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Memory is one remembered fact.
type Memory struct {
	Fact, Saved string
}

// MemoriesOptions tune a Memories list.
type MemoriesOptions struct {
	Count, Empty, Remove string
}

// Memories lists remembered facts with delete.
func Memories(label string, facts *[]Memory, o MemoriesOptions) ui.Element {
	c := ui.Current()
	if label == "" || facts == nil {
		panic(fmt.Sprintf("agent: Memories %q needs a label and facts", label))
	}
	seen := map[string]bool{}
	for _, m := range *facts {
		if m.Fact == "" || seen[m.Fact] {
			panic(fmt.Sprintf("agent: Memories %q facts must be unique and not empty", label))
		}
		seen[m.Fact] = true
	}
	def(&o.Count, "%d remembered")
	def(&o.Empty, "Nothing remembered yet")
	def(&o.Remove, "Forget")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Role(ui.RoleList).Label(label)
	gen := listGen()
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, 0, t.Space(1), 0)).Children(func() {
			tile("brain", s.Palette.Accent, t.Space(7))
			ui.Text(label).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
			kit.Numeric(func() string { return fmt.Sprintf(o.Count, len(*facts)) }).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{})
		})
		list := ui.Column().Style(s.Width(s.Fill))
		list.Children(func() {
			ui.DynamicOn(gen.Get, func(int) {
				if len(*facts) == 0 {
					empty := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(5)))
					kit.Arrive(empty, s.Transform{}, 0).Children(func() {
						ui.Icon(icon.Must("brain")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
						kit.Muted(o.Empty)
					})
					return
				}
				for i, m := range *facts {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius), rowMotion).Key(m.Fact)
					rowHot := wireHover(row)
					kit.Arrive(row, s.Transform{Y: t.Space(1)}, time.Duration(i)*30*time.Millisecond)
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get()))
					}, ui.Snappy).Get))
					row.Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Text(m.Fact)
							if m.Saved != "" {
								kit.Muted(m.Saved).Style(s.FontSize(t.Rem(0.75)))
							}
						})
						del := kit.Press(ui.ButtonBase().Label(o.Remove+" "+m.Fact).Tooltip(o.Remove).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
						delHot := wireHover(del)
						del.Style(s.Opacity(ui.AnimateTo(func() float32 {
							return max(unit(rowHot.Get()), unit(del.Focused()), 0.45)
						}, ui.Snappy).Get))
						del.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.12 * unit(delHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(delHot.Get())) }, ui.Snappy).Get)).
							Children(func() { ui.Icon(icon.Must("trash-2")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
						idx := i
						del.OnClick(func() {
							*facts = slices.Delete(slices.Clone(*facts), idx, idx+1)
							bumpList(gen)
							root.SetChanged()
							sound.Play(sound.Delete)
							kit.Log("Memories", "forgot", "left", len(*facts))
						})
					})
				}
			})
		})
	})
	return root
}
