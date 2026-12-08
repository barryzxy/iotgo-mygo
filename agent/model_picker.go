package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/brand"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Model is one choice of a ModelPicker.
type Model struct {
	Name, Description, Speed, Cost, Provider string
}

// ModelPicker lists models with speed and cost tags.
func ModelPicker(label string, models []Model, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(models) == 0 || selected == nil || *selected < -1 || *selected >= len(models) {
		panic(fmt.Sprintf("agent: ModelPicker %q needs a label, models and a choice or -1", label))
	}
	seen := map[string]bool{}
	for _, m := range models {
		if m.Name == "" || seen[m.Name] {
			panic(fmt.Sprintf("agent: ModelPicker %q models need unique names", label))
		}
		seen[m.Name] = true
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	gen := listGen()
	picked := ""
	if *selected >= 0 && *selected < len(models) {
		picked = models[*selected].Name
	}
	onFrame(func() string { return modelsKey(models) }, func(_, _ string) {
		if picked == "" {
			return
		}
		for i, m := range models {
			if m.Name == picked {
				if i != *selected {
					*selected = i
					bumpList(gen)
				}
				return
			}
		}
	})
	return root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			for i, m := range models {
				on := i == *selected
				b := kit.Press(ui.ButtonBase().Label(m.Name).Key(m.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Checked(on))
				bHot := wireHover(b)
				kit.Arrive(b, s.Transform{Y: t.Space(1.5)}, time.Duration(i)*30*time.Millisecond)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					bg := s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
					if on {
						bg = s.Palette.Accent.Alpha(0.1)
					}
					return bg
				}, ui.Snappy).Get)).Children(func() {
					ink := s.Palette.TextMuted
					if on {
						ink = s.Palette.Accent
					}
					modelTile(m.Provider, ink, t.Space(8))
					ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Text(m.Name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
							if m.Speed != "" {
								tag(m.Speed)
							}
							if m.Cost != "" {
								tag(m.Cost)
							}
						})
						if m.Description != "" {
							kit.Muted(m.Description).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
						}
					})
					check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
					check.Style(s.Opacity(ui.AnimateTo(func() float32 { return unit(on) }, ui.Snappy).Get))
				})
				idx := i
				pick := func() {
					if *selected != idx {
						picked = m.Name
						*selected = idx
						bumpList(gen)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("ModelPicker", "selected", "index", idx)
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
}

// modelTile shows a brand logo, else a sparkles glyph.
func modelTile(provider string, ink s.Color, side float32) {
	c := ui.Current()
	svg := brand.Get(provider)
	if svg == nil {
		tile("sparkles", ink, side)
		return
	}
	t := ui.Untrack(c.Theme)
	ui.Box().Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(ink.Alpha(0.12))).
		Children(func() { ui.Icon(svg).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
}
