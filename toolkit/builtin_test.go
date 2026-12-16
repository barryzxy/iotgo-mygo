package toolkit

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/tmaitools"
	"github.com/egoist/mygo/ui"
)

// TestBuiltinDraws 钉内置目录接得上。目录校验在 tmaitools 那边，这一包只能从页面
// 那一头触发：Page 装配那一趟会 check 整份目录，图标名写错、id 撞号都在这里 panic，
// 不等人选到那一行才露馅。逐件再各画一遍，是因为签名记错属于编译期，把 label 传空、
// 把宿主指针传成 nil 这一类只在真画的那一趟才炸。
func TestBuiltinDraws(t *testing.T) {
	groups := Builtin()
	var section, tool string
	ui.Render(func() {
		tmaitools.Page(&section, &tool, groups, tmaitools.PageOptions{})
	}, 400, 600, 1)

	n := 0
	for _, g := range groups {
		var tools []tmaitools.Tool
		tools = append(tools, g.Tools...)
		for _, sec := range g.Sections {
			tools = append(tools, sec.Tools...)
		}
		for _, tl := range tools {
			n++
			if tl.Build == nil {
				t.Errorf("builtin tool %q has no panel", tl.ID)
				continue
			}
			build := tl.Build
			t.Run(tl.ID, func(t *testing.T) { ui.Render(build, 400, 600, 1) })
		}
	}
	// 少一件多半是拼接时漏了一整个 Section：页面不会报错，只是那一档点不出东西。
	if n < 12 {
		t.Errorf("Builtin has %d tools, want the twelve panels it ships with", n)
	}
}
