package navigation

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 关闭叉叉只在指针落在标签上时浮现、离开后淡出；槽位常驻，标签宽度不随悬停跳动。
// 选中的卡片悬停不抬底色，区域内多出来的墨色只可能是叉叉本身。
func TestTabBarCloseShowsOnHover(t *testing.T) {
	selected := 0
	tt := uitest.Open(t, func() {
		TabBar(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
			Look: TabLookCard, Overflow: TabOverflowNone, Closable: true,
		})
	}, 400, 80)
	settles(t, tt, "mounted")
	r := find(t, tt, "Close One")
	bg := ui.LightTheme().Surface
	ink := func() int {
		img := tt.Image()
		n := 0
		for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
			for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
				p := img.RGBAAt(x, y)
				delta := func(a, b uint8) int {
					d := int(a) - int(b)
					if d < 0 {
						return -d
					}
					return d
				}
				if delta(p.R, bg.R)+delta(p.G, bg.G)+delta(p.B, bg.B) > 90 {
					n++
				}
			}
		}
		return n
	}
	if n := ink(); n != 0 {
		t.Fatalf("the idle close button already paints %d ink pixels", n)
	}
	if err := tt.Hover("One"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "hovered")
	if ink() == 0 {
		t.Fatal("hovering the tab did not surface the close button")
	}
	tt.MoveTo(ui.Point{X: 390, Y: 70})
	settles(t, tt, "left")
	if n := ink(); n != 0 {
		t.Fatalf("the close button kept %d ink pixels after the pointer left", n)
	}
}

// AddMenu 使「+」成为菜单触发器：选条目跑宿主动作，Added 不再触发。
func TestTabBarAddMenu(t *testing.T) {
	selected, added, fresh := 0, 0, 0
	tt := uitest.Open(t, func() {
		TabBar(&selected, []TabItem{{Label: "One"}}, TabBarOptions{
			Overflow: TabOverflowNone, Addable: true,
			Added: func() { added++ },
			AddMenu: func(m *ui.Menu) {
				m.Item("Fresh").OnClick(func() { fresh++ })
			},
		})
	}, 400, 80)
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Add tab"); !ok {
		t.Fatal("the add button is no menu trigger")
	}
	click(t, tt, "Add tab")
	// 菜单画在窗口内的上层 layer，同名时 Click 先命中菜单条目。
	click(t, tt, "Fresh")
	if fresh != 1 || added != 0 {
		t.Errorf("menu pick ran %d times, Added ran %d times", fresh, added)
	}
	quiet(t, tt)
}

// 溢出「…」挂载即建、随滚动范围反应式显隐：宽行里不在无障碍树中，拉窄才出现；
// 菜单选被遮住的标签既切换也揭示，MoreExtra 在分隔线后追加宿主条目。
func TestTabBarOverflowMenu(t *testing.T) {
	selected, extra := 0, 0
	items := []TabItem{{Label: "One"}, {Label: "Two"}, {Label: "Three"},
		{Label: "Four"}, {Label: "Five"}, {Label: "Six"}}
	bar := func(width float32) *ui.Tester {
		// 窗口要高：菜单挂在条下方，矮窗口里它只能伸出窗外，点不到。
		return uitest.Open(t, func() {
			TabBar(&selected, items, TabBarOptions{
				Overflow: TabOverflowScroll,
				Layout:   func(root ui.Element) { root.Style(style.Width(width)) },
				MoreExtra: func(m *ui.Menu) {
					m.Item("Extra").OnClick(func() { extra++ })
				},
			})
		}, 500, 400)
	}
	wide := bar(500)
	settles(t, wide, "wide")
	if _, ok := wide.Find("More tabs"); ok {
		t.Fatal("the wide row still shows the overflow button")
	}
	narrow := bar(160)
	settles(t, narrow, "narrow")
	if _, ok := narrow.AccessByRole(ui.RoleMenuButton, "More tabs"); !ok {
		t.Fatal("the narrow row has no overflow menu button")
	}
	click(t, narrow, "More tabs")
	click(t, narrow, "Six")
	settles(t, narrow, "reveal")
	if selected != 5 {
		t.Fatalf("picking Six left selected at %d", selected)
	}
	if r := find(t, narrow, "Six"); r.X < 0 || r.X+r.W > 161 {
		t.Fatalf("the chosen tab was not revealed: %+v", r)
	}
	click(t, narrow, "More tabs")
	click(t, narrow, "Extra")
	if extra != 1 {
		t.Fatalf("the extra entry ran %d times", extra)
	}
	quiet(t, narrow)
}

// 挂载时选中项在远端：揭示的 Watch 那一趟还没有布局，视口首次有尺寸时要补
// 一次滚动，否则活动标签停在看不见的地方（窄窗口恢复会话时必撞）。
func TestTabBarRevealsSelectedOnMount(t *testing.T) {
	selected := 5
	items := []TabItem{{Label: "One"}, {Label: "Two"}, {Label: "Three"},
		{Label: "Four"}, {Label: "Five"}, {Label: "Six"}}
	tt := uitest.Open(t, func() {
		TabBar(&selected, items, TabBarOptions{
			Overflow: TabOverflowScroll,
			Layout:   func(root ui.Element) { root.Style(style.Width(160)) },
		})
	}, 500, 80)
	settles(t, tt, "mounted")
	if r := find(t, tt, "Six"); r.X < 0 || r.X+r.W > 161 {
		t.Fatalf("the selected tab was not revealed on mount: %+v", r)
	}
	quiet(t, tt)
}

// 宿主把条拉宽时「+」仍紧跟最后一枚标签，而不是被推到行最右。
func TestTabBarAddFollowsLastTab(t *testing.T) {
	selected := 0
	tt := uitest.Open(t, func() {
		TabBar(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
			Overflow: TabOverflowScroll, Addable: true,
			Layout: func(root ui.Element) { root.Style(style.Width(480)) },
		})
	}, 500, 80)
	settles(t, tt, "mounted")
	last := find(t, tt, "Two")
	add := find(t, tt, "Add tab")
	if add.X < last.X+last.W || add.X > last.X+last.W+40 {
		t.Fatalf("add sits at %g, want right after the tab ending at %g", add.X, last.X+last.W)
	}
	quiet(t, tt)
}
