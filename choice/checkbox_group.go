package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckboxGroupOptions tune a CheckboxGroup.
type CheckboxGroupOptions struct {
	AllLabel string
}

// CheckboxGroup is checks under a parent that goes mixed.
func CheckboxGroup(labels []string, selected *[]string, o CheckboxGroupOptions) ui.Element {
	distinct("CheckboxGroup", labels)
	subset("CheckboxGroup", labels, selected)
	if o.AllLabel == "" {
		o.AllLabel = "Select all"
	}
	t := ui.Current().Theme()
	allSig := ui.NewSignal(ui.CheckOff)
	ui.Effect(func() {
		n := len(*selected)
		switch {
		case n == 0:
			allSig.Set(ui.CheckOff)
		case n == len(labels):
			allSig.Set(ui.CheckOn)
		default:
			allSig.Set(ui.CheckMixed)
		}
	})
	var root ui.Element
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.CheckboxState(allSig, o.AllLabel).Style(s.Gap(t.Space(2))).Key("all").OnChange(func() {
			if len(*selected) == len(labels) {
				*selected = nil
			} else {
				*selected = slices.Clone(labels)
			}
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("CheckboxGroup", "all", "count", len(*selected))
		})
		ui.Column().Style(s.PaddingStart(t.Space(6)), s.Gap(t.Space(2))).Children(func() {
			for _, label := range labels {
				lbl := label
				member := ui.NewSignal(slices.Contains(*selected, lbl))
				ui.Effect(func() {
					member.Set(slices.Contains(*selected, lbl))
				})
				chk := ui.CheckboxBase(member).Label(lbl).Style(s.Gap(t.Space(2))).Key(lbl)
				chk.Children(func() {
					box(member.Get, func() bool { return false })
					ui.Text(lbl)
				})
				chk.OnChange(func() {
					*selected = flip(*selected, lbl)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("CheckboxGroup", "toggled", "count", len(*selected))
				})
			}
		})
	})
}
