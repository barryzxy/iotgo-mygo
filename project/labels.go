package project

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Labels toggles colored label picker; cue Toggle.
func Labels(labels []string, selected *[]bool) ui.Element {
	c := ui.Current()
	if len(labels) == 0 || selected == nil || len(*selected) != len(labels) {
		panic("project: Labels needs labels and selection")
	}
	unique("Labels", labels)
	t := ui.Untrack(c.Theme)
	// at 每次现查标签在宿主切片里的位次：名单换过顺序后，装配时的下标就指错了格子。
	at := func(label string) int {
		return slices.IndexFunc(labels, func(l string) bool { return l == label })
	}
	// 每个标签一条开关信号：chip 的色、勾与 Checked 都读它，点一下自己翻面，
	// Watch 再把值抄回宿主切片——抄回去时按标签名找人，不按旧下标。
	sigs := make([]*ui.Signal[bool], len(labels))
	for i := range labels {
		name := labels[i]
		sigs[i] = ui.NewSignal((*selected)[i])
		ui.Watch(sigs[i].Get, func(v, _ bool) {
			if j := at(name); j >= 0 {
				(*selected)[j] = v
			}
		})
	}
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, label := range labels {
			ink := labelInk(t, label)
			on := func() bool { return sigs[i].Get() }
			b := pill(label, on, ink, func() {
				ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
				ui.Text(label).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				// 勾只在选中时占位：Show 读信号，取消时它自己收回去。
				ui.Show(on, func() {
					kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0)
				})
			})
			kit.Stagger(root, b, i).Key(label)

			b.OnClick(func() {
				sigs[i].Set(!sigs[i].Peek())
				sound.Play(sound.Toggle)
				kit.Log("Labels", "toggled", "label", label, "selected", sigs[i].Peek())
			})
		}
	})
	return root
}
