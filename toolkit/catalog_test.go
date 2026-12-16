package toolkit

import (
	"slices"
	"testing"
)

// TestCheckCatalog 钉目录的硬错误。这些都编得过、跑得起来，只在人点到那一行
// 时才露馅：缺 id 或缺名称的行没法点，撞号的 id 让选中态跳到另一件上去，
// 图标名写错则是取用时才 panic——check 把它们一并挪到装配那一轮。
func TestCheckCatalog(t *testing.T) {
	panics(t, "empty catalog", func() { check(nil) })
	panics(t, "group without name", func() {
		check([]Group{{ID: "g", Sections: []Section{{ID: "s", Name: "S"}}}})
	})
	panics(t, "section without id", func() {
		check([]Group{{ID: "g", Name: "G", Sections: []Section{{Name: "S"}}}})
	})
	panics(t, "duplicate section id", func() {
		check([]Group{{ID: "g", Name: "G", Sections: []Section{{ID: "s", Name: "One"}, {ID: "s", Name: "Two"}}}})
	})
	panics(t, "tool without id", func() {
		check([]Group{{ID: "g", Name: "G", Tools: []Tool{{Name: "No id", Icon: "binary"}}}})
	})
	panics(t, "tool without name", func() {
		check([]Group{{ID: "g", Name: "G", Tools: []Tool{{ID: "t", Icon: "binary"}}}})
	})
	panics(t, "duplicate tool id", func() {
		check([]Group{{ID: "g", Name: "G", Tools: []Tool{
			{ID: "t", Name: "One", Icon: "binary"}, {ID: "t", Name: "Two", Icon: "binary"},
		}}})
	})
	// id 是全目录的路由标识，不是本节内的序号：两个大分类各写一件 base64，
	// 宿主存档里那个 "base64" 就说不清是哪一件。
	panics(t, "tool id reused across groups", func() {
		check([]Group{
			{ID: "g1", Name: "G1", Tools: []Tool{{ID: "t", Name: "One", Icon: "binary"}}},
			{ID: "g2", Name: "G2", Tools: []Tool{{ID: "t", Name: "Two", Icon: "binary"}}},
		})
	})
	// 只写 Tools 的那一档展开成与 Group 同 id 的分节，所以它与显式的同名分节必撞。
	// 这条最容易踩：改目录的人看到的是两处不同写法，check 看到的才是同一个 id。
	panics(t, "loose tools clash with a section of the group's id", func() {
		check([]Group{{ID: "g", Name: "G", Sections: []Section{{ID: "g", Name: "Explicit"}},
			Tools: []Tool{{ID: "t", Name: "One", Icon: "binary"}}}})
	})
	panics(t, "icon outside the library", func() {
		check([]Group{{ID: "g", Name: "G", Tools: []Tool{{ID: "t", Name: "One", Icon: "not-a-real-glyph"}}}})
	})
	check(fixture())
	check([]Group{{ID: "g", Name: "G", Tools: []Tool{{ID: "t", Name: "One"}}}}) // 留空图标退成 toolbox，不算错
}

// TestGroupSections 钉「只给 Tools 不给 Sections」那条简写怎么展开：与 Group 同名
// 的一节排在显式分节之后，于是「先写分组、再补几件散」的目录也点得着。
func TestGroupSections(t *testing.T) {
	groups := fixture()
	var got []string
	for _, sec := range groups[0].sections() {
		got = append(got, sec.ID)
	}
	if want := []string{"a1", "a2", "a3"}; !slices.Equal(got, want) {
		t.Errorf("sections %v, want %v", got, want)
	}
	loose := groups[1].sections()
	if len(loose) != 1 || loose[0].ID != "grp-b" || loose[0].Name != "Bravo" || len(loose[0].Tools) != 1 {
		t.Errorf("loose tools expanded to %+v", loose)
	}
	// allSections 是左栏与搜索共用的那一条：空档也要在里面，否则那一行压根不画。
	var all []string
	for _, sec := range allSections(groups) {
		all = append(all, sec.ID)
	}
	if want := []string{"a1", "a2", "a3", "grp-b"}; !slices.Equal(all, want) {
		t.Errorf("all sections %v, want %v", all, want)
	}
	if _, ok := sectionByID(groups, "a3"); !ok {
		t.Error("the empty section is missing from the rail")
	}
	// toolByID 连同分节一起回：列表行与面板区都要知道这一件住在哪一档。
	tl, sec, ok := toolByID(groups, "loose")
	if !ok || tl.Name != "Bravo pane" || sec.ID != "grp-b" {
		t.Errorf("toolByID returned %+v/%+v/%v", tl, sec, ok)
	}
}

// TestBuiltinDraws 钉内置目录接得上：它能过 check（图标名都在库内、id 不撞），
// 每件都有面板，且面板真画得出来。签名记错是编译期的事，但把 label 传空、
// 把宿主指针传 nil 这一类只在画的那一趟才炸。
func TestBuiltinDraws(t *testing.T) {
	groups := Builtin()
	check(groups)
	n := 0
	for _, g := range groups {
		for _, sec := range g.sections() {
			for _, tl := range sec.Tools {
				n++
				if tl.Build == nil {
					t.Errorf("builtin tool %q has no panel", tl.ID)
					continue
				}
				build := tl.Build
				t.Run(tl.ID, func(t *testing.T) { render(build) })
			}
		}
	}
	if n < 4 {
		t.Errorf("Builtin has %d tools, want at least the four code panels", n)
	}
}
