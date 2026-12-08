package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Template is one project template; Icon is optional.
type Template struct {
	Title, Description, Icon string
}

// Templates shows template cards; cue Select.
func Templates(templates []Template, selected *int) ui.Element {
	c := ui.Current()
	if len(templates) == 0 || selected == nil || *selected < -1 || *selected >= len(templates) {
		panic("project: Templates needs templates and a selection in range")
	}
	titles := make([]string, len(templates))
	for i, template := range templates {
		if template.Description == "" {
			panic(fmt.Sprintf("project: Templates %q needs a description", template.Title))
		}
		titles[i] = template.Title
	}
	unique("Templates", titles)
	t := ui.Untrack(c.Theme)
	// 选中项是全组共享的一条信号：色、边、勾章与 Checked 都读它，点哪张卡
	// 哪张自己亮起来，别在装配时把 on 算死。
	selectedSig := ptrInt(selected)
	// at 每次现查标题在宿主切片里的位次：名单换过顺序后，装配时的下标就指错了卡。
	at := func(title string) int {
		return slices.IndexFunc(templates, func(template Template) bool { return template.Title == title })
	}
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, template := range templates {
			on := func() bool { return selectedSig.Get() == at(template.Title) }
			mark := template.Icon
			if mark == "" {
				mark = "layout-template"
			}
			b := kit.Press(ui.ButtonBase().Label(template.Title).Key(template.Title).Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius)).Checked(on))
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, 0.5*unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.08), unit(on()))
			}, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					tile(mark, s.Palette.Accent)
					ui.Box().Style(s.Grow(1))
					// 勾章只在选中时存在：交给 Show，切走时它自己收回去。
					ui.Show(on, func() {
						badge := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
						kit.Arrive(badge, s.Transform{Scale: 0.4}, 0).Children(func() {
							glyph("check", 12)
						})
					})
				})
				ui.Text(template.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill))
				kit.Muted(template.Description).Style(s.FontSize(t.Rem(0.72)), s.Wrap(true), s.Width(s.Fill))
			})
			b.OnClick(func() {
				j := at(template.Title)
				if j < 0 || selectedSig.Peek() == j {
					return
				}
				selectedSig.Set(j)
				sound.Play(sound.Select)
				kit.Log("Templates", "selected", "index", j)
			})
		}
	})
	return root
}
