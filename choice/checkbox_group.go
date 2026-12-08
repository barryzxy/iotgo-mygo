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
	t := ui.Untrack(ui.Current().Theme)
	// selected 是普通指针，不跟动：派生读数在建件时算好，谁改它谁在 handler 里一并刷新。
	allSig := ui.NewSignal(checkAll(labels, *selected))
	members := make([]*ui.Signal[bool], len(labels))
	for i, label := range labels {
		members[i] = ui.NewSignal(slices.Contains(*selected, label))
	}
	sync := func() {
		allSig.Set(checkAll(labels, *selected))
		for i, member := range members {
			member.Set(slices.Contains(*selected, labels[i]))
		}
	}
	var root ui.Element
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.CheckboxState(allSig, o.AllLabel).Style(s.Gap(t.Space(2))).Key("all").OnChange(func() {
			if len(*selected) == len(labels) {
				*selected = nil
			} else {
				*selected = slices.Clone(labels)
			}
			sync()
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("CheckboxGroup", "all", "count", len(*selected))
		})
		ui.Column().Style(s.PaddingStart(t.Space(6)), s.Gap(t.Space(2))).Children(func() {
			for i, label := range labels {
				lbl := label
				member := members[i]
				chk := ui.CheckboxBase(member).Label(lbl).Style(s.Gap(t.Space(2))).Key(lbl)
				chk.Children(func() {
					box(member.Get, nil)
					ui.Text(lbl)
				})
				chk.OnChange(func() {
					*selected = flip(*selected, lbl)
					sync()
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("CheckboxGroup", "toggled", "count", len(*selected))
				})
			}
		})
	})
}

// checkAll is the parent box state a selection implies.
func checkAll(labels []string, selected []string) ui.CheckState {
	switch len(selected) {
	case 0:
		return ui.CheckOff
	case len(labels):
		return ui.CheckOn
	default:
		return ui.CheckMixed
	}
}
