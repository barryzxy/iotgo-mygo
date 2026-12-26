package data

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCheckTree(t *testing.T) {
	nodes := []Node{{"Fruit", []Node{{"Apple", nil}, {"Pear", nil}}}, {"Kale", nil}}
	checked := ui.NewSet[string]()
	tt := uitest.Open(t, func() {
		CheckTree("Food", nodes, checked)
	}, 400, 400)
	before := baseline()
	click(t, tt, "Fruit")
	if !checked.Has("Fruit/Apple") || !checked.Has("Fruit/Pear") || checked.Len() != 2 {
		t.Fatalf("parent check: %d checked", checked.Len())
	}
	click(t, tt, "Apple")
	if checked.Has("Fruit/Apple") || !checked.Has("Fruit/Pear") {
		t.Fatalf("leaf uncheck failed")
	}
	click(t, tt, "Fruit")
	if checked.Len() != 2 {
		t.Errorf("mixed parent click: %d checked", checked.Len())
	}
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	panics(t, "slash", func() {
		render(func() { CheckTree("x", []Node{{"a/b", nil}}, ui.NewSet[string]()) })
	})
	quiet(t, tt)
}

func TestDirTree(t *testing.T) {
	dirs := []Dir{{"src", 12, []Dir{{"lib", 4, nil}}}, {"docs", 3, nil}}
	open := ui.NewSet[string]()
	chosen := ""
	tt := uitest.Open(t, func() { DirTree("Files", dirs, open, &chosen, DirTreeOptions{}) }, 400, 400)
	if tt.HasText("lib") || !tt.HasText("12") {
		t.Fatalf("start %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Expand src")
	// 折叠带入的行由打开它的同一帧生成，立刻就位；
	// 折叠欠下的就是这些行。
	if !open.Has("src") || !tt.HasText("lib") {
		t.Fatalf("open: %q", tt.Texts())
	}
	settles(t, tt, "opened")
	click(t, tt, "lib")
	if chosen != "src/lib" {
		t.Errorf("chose %q", chosen)
	}
	cues(t, before, sound.Toggle, sound.Select)
	panics(t, "negative count", func() {
		render(func() {
			s := ""
			DirTree("x", []Dir{{"a", -1, nil}}, ui.NewSet[string](), &s, DirTreeOptions{})
		})
	})
}

// TestTree 检查笔记浏览器列：文件夹与笔记同列，
// 关闭文件夹隐藏子行。
func TestTree(t *testing.T) {
	hits := 0
	items := []Item{
		{Key: "f1", Name: "Ports", Folder: true, Count: 2, ShowCount: true, Children: []Item{
			{Key: "n1", Name: "502"},
			{Key: "n2", Name: "5060", Trailing: func() {
				cell := ui.Row().Label("Jump to line 3").Style(style.Gap(3), style.Padding(1, 5), style.Radius(7), style.Cursor(style.CursorPointer))
				cell.Children(func() { ui.Text("Line 3").Style(style.FontSize(10)) })
				cell.OnClick(func() {
					hits++
				})
			}},
		}},
		{Key: "f2", Name: "Sites", Folder: true, Count: 0, ShowCount: true},
	}
	open := ui.NewSet[string]()
	chosen := ""
	picked := ""
	opts := TreeOptions{Picked: func(key string) { picked = key }}
	tt := uitest.Open(t, func() { Tree("Notes", items, open, &chosen, opts) }, 400, 400)
	if tt.HasText("502") || !tt.HasText("Sites") {
		t.Fatalf("shut folder %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Expand Ports")
	if !open.Has("f1") || !tt.HasText("502") {
		t.Fatalf("open: %q", tt.Texts())
	}
	// 箭头只开合文件夹；意在查看内部的点击
	// 不应同时回答「你选了谁」。
	if chosen != "" {
		t.Errorf("the arrow chose %q", chosen)
	}
	settles(t, tt, "opened")
	click(t, tt, "5060")
	if chosen != "n2" {
		t.Fatalf("chose %q", chosen)
	}
	// 叶子选中当场通知宿主：视图只装配一次不会重读 chosen，
	// 打开笔记靠回调而非下一帧。
	if picked != "n2" {
		t.Errorf("picked %q, want n2", picked)
	}
	// 行内按钮归行自理：命中徽标跳编辑器且不改选中。
	click(t, tt, "Jump to line 3")
	if hits != 1 || chosen != "n2" {
		t.Errorf("trailing tap: hits %d, chose %q", hits, chosen)
	}
	// 文件夹行点击应展开内容，而非只命名目录。
	click(t, tt, "Sites")
	if chosen != "f2" || open.Has("f2") {
		t.Errorf("leaf folder: chose %q, open %v", chosen, open.Has("f2"))
	}
	// 文件夹行走 Tap；Picked 仍是上次叶子值，
	// 避免把文件夹当文件打开。
	if picked != "n2" {
		t.Errorf("the folder picked %q", picked)
	}
	cues(t, before, sound.Toggle, sound.Select, sound.Select)
	panics(t, "twin keys", func() {
		render(func() {
			s := ""
			Tree("x", []Item{{Key: "a", Name: "1"}, {Key: "a", Name: "2"}}, ui.NewSet[string](), &s, TreeOptions{})
		})
	})
	panics(t, "no rows", func() {
		render(func() {
			s := ""
			Tree("x", nil, ui.NewSet[string](), &s, TreeOptions{})
		})
	})
}

// TestTreeStale 检查选中行不在屏上时光标：笔记删、文件夹关、过滤变。
func TestTreeStale(t *testing.T) {
	items := []Item{{Key: "f1", Name: "Ports", Folder: true, Children: []Item{{Key: "n1", Name: "502"}}}}
	open := ui.NewSet[string]()
	// 无对应行的选中须把光标置 none；留 0 等同已选首行，
	// 首击无效。
	chosen := "gone"
	tapped := ""
	tt := uitest.Open(t, func() {
		Tree("Notes", items, open, &chosen, TreeOptions{Tap: func(key string) { tapped = key }})
	}, 400, 400)
	click(t, tt, "Ports")
	if tapped != "f1" || chosen != "f1" {
		t.Fatalf("stale choice: tapped %q, chose %q", tapped, chosen)
	}
	// Tap 接管折叠；树不自行开合，宿主一次手势决定打开与落点。
	if open.Has("f1") {
		t.Error("Tap was given but the tree folded the folder too")
	}
	quiet(t, tt)
}

// TestTreeEmpty 检查空列仍显示空状态文案。
func TestTreeEmpty(t *testing.T) {
	open := ui.NewSet[string]()
	chosen := ""
	tt := uitest.Open(t, func() {
		Tree("Notes", nil, open, &chosen, TreeOptions{Empty: func() {
			ui.Text("Nothing Found")
		}})
	}, 400, 400)
	if !tt.HasText("Nothing Found") {
		t.Fatalf("empty %q", tt.Texts())
	}
	quiet(t, tt)
}

// TestTreeKids 检查宿主列出无子节点的关闭文件夹：
// 箭头仍须显示，即使本帧无 Children。
func TestTreeKids(t *testing.T) {
	items := []Item{{Key: "f1", Name: "Ports", Folder: true, Kids: true}, {Key: "n9", Name: "502"}}
	open := ui.NewSet[string]()
	chosen := ""
	tt := uitest.Open(t, func() {
		Tree("Notes", items, open, &chosen, TreeOptions{})
	}, 400, 400)
	if _, ok := tt.Find("Expand 502"); ok {
		t.Fatal("a note row was given an arrow to open")
	}
	click(t, tt, "Expand Ports")
	if !open.Has("f1") || chosen != "" {
		t.Fatalf("kids fold: open %v, chose %q", open.Has("f1"), chosen)
	}
	quiet(t, tt)
}

func TestJSONTree(t *testing.T) {
	var v any
	if err := json.Unmarshal([]byte(`{"name":"Ada","age":36,"tags":["x"],"ok":true,"none":null}`), &v); err != nil {
		t.Fatal(err)
	}
	th := ui.LightTheme()
	open := ui.NewSet[string]()
	tt := uitest.Open(t, func() { JSONTree("Payload", v, open, JSONTreeOptions{}) }, 400, 400)
	if !tt.HasText("{5}") || tt.HasText(`"Ada"`) {
		t.Fatalf("closed %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Expand $")
	settles(t, tt, "opened")
	for _, want := range []string{`"Ada"`, "36", "true", "null", "[1]"} {
		if !tt.HasText(want) {
			t.Errorf("no %s in %q", want, tt.Texts())
		}
	}
	r := find(t, tt, `"Ada"`)
	if !tinted(tt, r, th.Success) {
		t.Error("strings are not in the success color")
	}
	cues(t, before, sound.Toggle)
	panics(t, "int", func() {
		render(func() { JSONTree("x", 3, ui.NewSet[string](), JSONTreeOptions{}) })
	})
}

// tinted 报告 r 内是否有接近颜色 k 的墨迹。
func tinted(tt *ui.Tester, r ui.Rect, k style.Color) bool {
	img := tt.Image()
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); near(p.R, k.R) && near(p.G, k.G) && near(p.B, k.B) {
				return true
			}
		}
	}
	return false
}

func TestKVTable(t *testing.T) {
	pairs := []Pair{{"Host", "a.dev"}, {"Port", "443"}}
	tt := uitest.Open(t, func() {
		KVTable("Server", pairs, KVTableOptions{})
	}, 500, 300)
	before := baseline()
	click(t, tt, "Copy Port")
	if tt.Clipboard() != "443" || !tt.FrameRequested() {
		t.Fatalf("copy: %q", tt.Clipboard())
	}
	th := ui.LightTheme()
	tt.Advance(500 * time.Millisecond)
	if !tinted(tt, find(t, tt, "Copy Port"), th.Success) {
		t.Error("no check after copying")
	}
	// 对勾保持约 1.5s，再淡出恢复。
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() || tinted(tt, find(t, tt, "Copy Port"), th.Success) {
		t.Error("check did not turn back")
	}
	cues(t, before, sound.Pop)
	panics(t, "twin keys", func() {
		render(func() { KVTable("x", []Pair{{"a", "1"}, {"a", "2"}}, KVTableOptions{}) })
	})
	quiet(t, tt)
}

func TestPropertyGrid(t *testing.T) {
	name, visible, size := "Box", false, 10.0
	tt := uitest.Open(t, func() {
		PropertyGrid("Layer", []Property{{Name: "Name", Value: &name}, {Name: "Visible", Value: &visible},
			{Name: "Size", Value: &size, Min: 0, Max: 100}})
	}, 500, 300)
	settles(t, tt, "grid")
	before := baseline()
	// Name 文本与编辑器标签一致：用 Tab 定位。
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !visible {
		t.Fatal("switch did not flip")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Type("2")
	tt.Frame()
	if name != "Box2" {
		t.Fatalf("name %q", name)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if size != 11 {
		t.Errorf("size %v", size)
	}
	cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	panics(t, "bad bounds", func() {
		render(func() {
			v := 5.0
			PropertyGrid("x", []Property{{Name: "n", Value: &v, Min: 10, Max: 1}})
		})
	})
	panics(t, "int", func() {
		render(func() { v := 5; PropertyGrid("x", []Property{{Name: "n", Value: &v}}) })
	})
}

// TestTreeDragRows 检查拖到另一行：落地值为 Drag 给出，
// 仅 Takes 的行响应；拖动 press 不算点击。
func TestTreeDragRows(t *testing.T) {
	items := []Item{
		{Key: "p1", Name: "Alpha"},
		{Key: "p2", Name: "Beta"},
		{Key: "n1", Name: "Note"},
	}
	var dropped []string
	open := ui.NewSet[string]()
	chosen := ""
	tt := uitest.Open(t, func() {
		Tree("Notes", items, open, &chosen, TreeOptions{
			Drag: func(key string) any {
				if key == "n1" {
					return "carry"
				}
				return nil
			},
			Takes: func(key string, v any) bool { return key == "p1" },
			Drop:  func(key string, v any) { dropped = append(dropped, key+":"+v.(string)) },
		})
	}, 400, 400)
	// Beta 不收拖入，行须静默而非猜测。
	drag(tt, find(t, tt, "Note"), find(t, tt, "Beta"), 0)
	if len(dropped) != 0 {
		t.Fatalf("dropped on a row that takes nothing: %v", dropped)
	}
	drag(tt, find(t, tt, "Note"), find(t, tt, "Alpha"), 0)
	if len(dropped) != 1 || dropped[0] != "p1:carry" {
		t.Fatalf("dropped %v, want the value on the row that took it", dropped)
	}
	// press 时即选中；开始拖的 press 带走行：
	// 拖放欠的是值，不是未曾发生的点击。
	if chosen != "n1" {
		t.Errorf("the drag left the choice at %q, want the row it carried", chosen)
	}
	// 不可拖行仍应正常响应点击。
	click(t, tt, "Beta")
	if chosen != "p2" {
		t.Errorf("click after the drags: chose %q", chosen)
	}
	// 可拖行亦同：拖源在列表行上，未移动的 press 算点击。
	// 可拖树若不再响应点击，侧栏等同失效。
	click(t, tt, "Note")
	if chosen != "n1" {
		t.Errorf("clicking a draggable row: chose %q, want %q", chosen, "n1")
	}
	quiet(t, tt)
}

// TestTreeRowMenu 检查行上下文菜单：副击打开宿主菜单，
// 拒供给行不弹出。左击仍选中；菜单标志与 press 选中分离。
func TestTreeRowMenu(t *testing.T) {
	renamed, removed := "", ""
	items := []Item{
		{Key: "f1", Name: "Ports", Folder: true},
		{Key: "n1", Name: "Note"},
	}
	open := ui.NewSet[string]()
	chosen := ""
	tt := uitest.Open(t, func() {
		Tree("Notes", items, open, &chosen, TreeOptions{
			Menu: func(key string) func(m *ui.Menu) {
				if key != "f1" {
					return nil
				}
				return func(m *ui.Menu) {
					m.Item("Rename").OnClick(func() {
						renamed = key
					})
					m.Separator()
					// 拒绝的操作仍显示但禁用；藏行会让人找不到。
					m.Item("Delete").Disabled(true).OnClick(func() {
						removed = key
					})
				}
			},
		})
	}, 400, 400)
	tt.RightClick("Ports")
	settles(t, tt, "row menu")
	if menu := tt.Menu(); len(menu) != 3 || menu[0] != "Rename" || menu[1] != "-" || menu[2] != "Delete" {
		t.Fatalf("menu %q, want the rename, a line and a disabled delete", menu)
	}
	// 宿主返回 nil 的行无菜单：空弹窗像坏了。
	tt.CloseMenu()
	tt.RightClick("Note")
	settles(t, tt, "row without a menu")
	if menu := tt.Menu(); menu != nil {
		t.Fatalf("a row with nothing to offer popped %q", menu)
	}
	tt.CloseMenu()
	tt.RightClick("Ports")
	settles(t, tt, "menu again")
	if err := tt.ChooseMenuItem("Rename"); err != nil {
		t.Fatalf("choose the item: %v", err)
	}
	if renamed != "f1" {
		t.Errorf("choosing the item left renamed %q, want the row's key", renamed)
	}
	if removed != "" {
		t.Errorf("a disabled item was chosen: %q", removed)
	}
	// 列表自身 press 未破坏：菜单最可能弄坏此处；
	// 只响应右键会像树忽略左击。
	click(t, tt, "Note")
	if chosen != "n1" {
		t.Errorf("click after a menu: chose %q, want %q", chosen, "n1")
	}
}

// TestTreeRowMenuKey 检查菜单键：打开光标下行的菜单，
// 重命名/删除无需指针。内核要求菜单挂在列表行上，
// TreeOptions.Menu 须交出——给箭头会静音菜单键。
func TestTreeRowMenuKey(t *testing.T) {
	items := []Item{
		{Key: "f1", Name: "Ports", Folder: true},
		{Key: "n1", Name: "Note"},
	}
	open := ui.NewSet[string]()
	chosen := ""
	tt := uitest.Open(t, func() {
		Tree("Notes", items, open, &chosen, TreeOptions{
			Menu: func(key string) func(m *ui.Menu) {
				if key != "f1" {
					return nil
				}
				return func(m *ui.Menu) {
					m.Item("Rename")
				}
			},
		})
	}, 400, 400)
	tt.Frame()
	tt.Click("Ports")
	tt.Key(0, ui.KeyContextMenu)
	settles(t, tt, "the menu key")
	if menu := tt.Menu(); len(menu) != 1 || menu[0] != "Rename" {
		t.Fatalf("the menu key opened %q over the chosen folder row, want its rename", menu)
	}
	// 菜单键跟光标非上次点击：移到无菜单叶子须不弹出。
	tt.CloseMenu()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyContextMenu)
	settles(t, tt, "the menu key on a leaf")
	if menu := tt.Menu(); menu != nil {
		t.Fatalf("the menu key popped %q for a row with nothing to offer", menu)
	}
}
