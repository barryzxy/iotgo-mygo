package data

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// TestTreeSubmit 检查回车与双击即提交：选择器靠这一下直接载入，
// 不必再摸角上的按钮；文件夹的两击只开合，不载入一份不存在的内容。
func TestTreeSubmit(t *testing.T) {
	items := []Item{{Key: "f1", Name: "Ports", Folder: true, Children: []Item{
		{Key: "n1", Name: "502"},
		{Key: "n2", Name: "802"},
	}}}
	open := ui.NewSet[string]()
	chosen := ""
	picked, submitted := 0, []string{}
	tt := uitest.Open(t, func() {
		Tree("Notes", items, open, &chosen, TreeOptions{
			Picked:    func(string) { picked++ },
			Submitted: func(k string) { submitted = append(submitted, k) },
		})
	}, 400, 400)
	click(t, tt, "Expand Ports")
	settles(t, tt, "opened")
	// 双击还没被选中的一行：同一位置两次按下、第二下带 clicks=2。
	// 第一击把光标放好，第二击才算提交。行在两击之间被重挂过
	// （选中改了外观，宿主也常被叫去重画），这一下仍要落进同一份内容。
	r := find(t, tt, "802")
	at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.ClickCount(at, 1)
	tt.ClickCount(at, 2)
	if len(submitted) != 1 || submitted[0] != "n2" {
		t.Fatalf("double click a fresh row: %q, want n2", submitted)
	}
	// 两击各报一次选中：光标先落一行、再把它交出去。宿主因此要把
	// Picked 当幂等的「选中了这行」，别在里面做只该做一次的事。
	if picked != 2 {
		t.Errorf("double click picked %d, want 2", picked)
	}
	submitted, picked = nil, 0
	// 单击只把光标放好：选中不等于要载入。
	click(t, tt, "502")
	if len(submitted) != 0 {
		t.Fatalf("a single click submitted %q", submitted)
	}
	// 光标已在行上，回车即提交。
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(submitted) != 1 || submitted[0] != "n1" {
		t.Fatalf("Enter: %q, want n1", submitted)
	}
	// 提交不再重复报选中：回车是把光标那行交出去，不是另选一行。
	if picked != 1 {
		t.Errorf("Enter picked %d, want 1", picked)
	}
	// 双击已选中的那一行也只提交一次：内核把两击合成一次激活。
	r = find(t, tt, "502")
	at = ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.ClickCount(at, 1)
	tt.ClickCount(at, 2)
	if len(submitted) != 2 || submitted[1] != "n1" {
		t.Fatalf("double click the chosen row: %q, want n1 twice", submitted)
	}
	// 双击文件夹不提交：它没有内容可载入，两击该发生的只是开合。
	r = find(t, tt, "Ports")
	at = ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.ClickCount(at, 1)
	tt.ClickCount(at, 2)
	if len(submitted) != 2 {
		t.Errorf("the folder submitted %q", submitted)
	}
}
