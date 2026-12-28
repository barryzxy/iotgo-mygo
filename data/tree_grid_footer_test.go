package data

import (
	"fmt"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// gridSpend 是页脚那句汇总：空选择时它给的就是提示，所以一句也答不出来是宿主的事，
// 件只负责按屏幕顺序把勾着的 key 递过去。
func gridSpend(keys []string) string {
	if len(keys) == 0 {
		return "Select rows to total their spend"
	}
	return fmt.Sprintf("%d selected: %s", len(keys), strings.Join(keys, ","))
}

// TestTreeGridFooterTotalsSelection 检查页脚的三件事：那句汇总跟着勾选走，清空那颗
// 只撤勾选不删数据，而一颗什么也撤不掉的按钮必须是 disabled。
func TestTreeGridFooterTotalsSelection(t *testing.T) {
	nodes := []gNode{
		{id: "Ports", size: 2, kids: []gNode{{id: "502", size: 11}, {id: "5060", size: 22}}},
		{id: "Drives", size: 3},
	}
	open := ui.NewSet[string]("Ports")
	sel := ui.NewSet[string]()
	heard := 0
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded:   open,
			Selected:   sel,
			ShowFooter: true,
			Summary:    gridSpend,
			RowLabel:   func(n gNode) string { return n.id },
			Compare:    gridWeigh,
			Checked:    func() { heard++ },
		})
	}, 500, 400)
	if !tt.HasText(gridSpend(nil)) {
		t.Fatalf("an empty selection leaves the footer mute: %q", tt.Texts())
	}
	a, ok := tt.AccessByRole(ui.RoleButton, "Reset selection")
	if !ok {
		t.Fatalf("the footer shows no reset button: %q", tt.Texts())
	}
	if !a.Disabled {
		t.Error("with nothing checked, the footer's reset button still takes clicks")
	}
	before := baseline()
	tick(t, tt, "502")
	if !tt.HasText("1 selected: 502") {
		t.Errorf("the note did not follow the check: %q", tt.Texts())
	}
	cues(t, before, sound.Toggle)
	// 勾父带一整枝，页脚按屏幕顺序说，父行排在它的孩子之前。
	tick(t, tt, "Ports")
	if !tt.HasText("3 selected: Ports,502,5060") {
		t.Errorf("the note read the subtree wrongly: %q", tt.Texts())
	}
	if heard != 2 {
		t.Fatalf("Checked ran %d times, want twice", heard)
	}
	// 清空：只撤勾选，行还在表上，数据一个没动。
	before = baseline()
	click(t, tt, "Reset selection")
	if sel.Len() != 0 {
		t.Errorf("resetting left %v", sel.PeekKeys())
	}
	if len(nodes) != 2 || !tt.HasText("502") || !tt.HasText("Drives") {
		t.Errorf("resetting the selection took rows off the table: %q", tt.Texts())
	}
	if !tt.HasText(gridSpend(nil)) {
		t.Errorf("the note kept the old tally: %q", tt.Texts())
	}
	if heard != 3 {
		t.Errorf("Checked ran %d times after reset, want three", heard)
	}
	cues(t, before, sound.Toggle)
	if a, ok := tt.AccessByRole(ui.RoleButton, "Reset selection"); !ok || !a.Disabled {
		t.Errorf("an empty selection left the reset button %+v", a)
	}
	settles(t, tt, "页脚")
}

// TestTreeGridRefusesFooterWithoutSelection 检查页脚的开工前那道拒：ShowFooter 说的是
// 「勾着的行」，没有可勾的一列或没人答这句话，画出来只是条空横杆。
func TestTreeGridRefusesFooterWithoutSelection(t *testing.T) {
	nodes := []gNode{{id: "a", size: 1}}
	base := func() TreeGridOptions[gNode, string] {
		return TreeGridOptions[gNode, string]{
			Expanded: ui.NewSet[string](), RowLabel: func(n gNode) string { return n.id },
			Compare: gridWeigh,
		}
	}
	panics(t, "footer with no selection set", func() {
		o := base()
		o.ShowFooter = true
		o.Summary = gridSpend
		render(func() { TreeGrid("x", nodes, gKey, gridKids, gridCols, gridCell, o) })
	})
	panics(t, "footer with no summary", func() {
		o := base()
		o.ShowFooter = true
		o.Selected = ui.NewSet[string]()
		render(func() { TreeGrid("x", nodes, gKey, gridKids, gridCols, gridCell, o) })
	})
}
