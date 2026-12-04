package navigation

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fixture 只保存模型和事件，不把 Result 的元素保留到下一帧。
type fixture struct {
	selected       int
	items          []Item
	opts           Options
	closed         []int
	added, changed int
	hidden         bool
}

// tester 使用固定测试时钟，避免动画测试取决于真实时间。
func (f *fixture) tester(t *testing.T, width, height int) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			if f.hidden {
				return
			}
			r := Tabs(c.Key("test-tabs"), &f.selected, f.items, f.opts)
			if r.Changed {
				f.changed++
			}
			if r.Added {
				f.added++
			}
			if r.Closed >= 0 {
				f.closed = append(f.closed, r.Closed)
			}
		})
	}, width, height, ui.TesterOptions{Now: time.Unix(0, 0)})
	settle(tt)
	return tt
}

// settle 推进虚拟时间，让动画停止后再检查命中区域。
func settle(tt *ui.Tester) { tt.Frame(); tt.Advance(time.Second); tt.Frame() }

// click 把找不到或被遮挡的控件当作测试失败，不能默默跳过输入。
func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	settle(tt)
}

// rect 返回真实布局边界，让断言验证组件自己的 Flex 配置而非框架常量。
func rect(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q", label)
	}
	return r
}

// 点击、禁用跳过与四向键盘导航都通过公共组件操作真实模型。
func TestSelection(t *testing.T) {
	for _, placement := range []Placement{Top, Bottom, Left, Right} {
		t.Run(fmt.Sprint(placement), func(t *testing.T) {
			f := fixture{items: []Item{{Label: "Alpha"}, {Label: "Blocked", Disabled: true}, {Label: "Gamma"}}, opts: Options{Placement: placement, Layout: func(e ui.Element) { e.FillWidth().Height(180) }}}
			tt := f.tester(t, 500, 240)
			click(t, tt, "Gamma")
			if f.selected != 2 || f.changed != 1 {
				t.Fatalf("selection %d changes %d", f.selected, f.changed)
			}
			tt.Key(0, ui.KeyHome)
			if f.selected != 0 {
				t.Fatal("Home did not select first")
			}
			key := ui.KeyRight
			if f.opts.vertical() {
				key = ui.KeyDown
			}
			tt.Key(0, key)
			if f.selected != 2 {
				t.Fatalf("disabled tab not skipped: %d", f.selected)
			}
			tt.Key(0, ui.KeyEnd)
			if f.selected != 2 {
				t.Fatal("End did not select last")
			}
		})
	}
}

// 拦截点击和键盘时模型保持原值，允许后同一条路径能成功切换。
func TestBeforeLeave(t *testing.T) {
	allow, calls := false, 0
	f := fixture{items: []Item{{Label: "Alpha"}, {Label: "Beta"}, {Label: "Gamma"}}}
	f.opts.BeforeLeave = func(from, to int) bool { calls++; return allow }
	tt := f.tester(t, 500, 120)
	click(t, tt, "Beta")
	if f.selected != 0 || calls != 1 || f.changed != 0 {
		t.Fatalf("rejected click: %d/%d/%d", f.selected, calls, f.changed)
	}
	tt.Key(0, ui.KeyRight)
	settle(tt)
	if f.selected != 0 || calls != 2 {
		t.Fatalf("rejected key: %d/%d", f.selected, calls)
	}
	allow = true
	tt.Key(0, ui.KeyRight)
	settle(tt)
	if f.selected != 1 || f.changed != 1 || calls != 3 {
		t.Fatalf("accepted key: %d/%d/%d", f.selected, f.changed, calls)
	}
	f.selected = 2
	tt.Frame()
	if calls != 3 {
		t.Fatal("programmatic selection must not run guard")
	}
}

// 关闭未选中页签不切换，Delete 只对可关闭项生效，禁用新增不上报。
func TestCloseAndAdd(t *testing.T) {
	f := fixture{items: []Item{{Label: "Alpha", NoClose: true}, {Label: "Beta"}}, opts: Options{Closable: true, Addable: true}}
	tt := f.tester(t, 400, 120)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close tab: Beta"); !ok {
		t.Fatal("关闭按钮被页签叶节点吞入无障碍树")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close tab: Alpha"); ok {
		t.Fatal("NoClose 项仍然暴露关闭按钮")
	}
	click(t, tt, "Close tab: Beta")
	if f.selected != 0 || !slices.Equal(f.closed, []int{1}) {
		t.Fatalf("close selected %d events %v", f.selected, f.closed)
	}
	click(t, tt, "Alpha")
	tt.Key(0, ui.KeyDelete)
	if len(f.closed) != 1 {
		t.Fatal("NoClose accepted Delete")
	}
	click(t, tt, "Beta")
	tt.Key(0, ui.KeyDelete)
	if !slices.Equal(f.closed, []int{1, 1}) {
		t.Fatalf("Delete events: %v", f.closed)
	}
	click(t, tt, "Add tab")
	if f.added != 1 {
		t.Fatalf("add events: %d", f.added)
	}
	f.opts.AddDisabled = true
	tt.Frame()
	r := rect(t, tt, "Add tab")
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if f.added != 1 {
		t.Fatal("disabled add fired")
	}
	f.items = f.items[:1]
	tt.Frame()
	if f.selected != 0 {
		t.Fatal("removed last selection was not clamped")
	}
	f.items = nil
	tt.Frame()
	if f.selected != -1 {
		t.Fatal("empty list has a selected index")
	}
	f.items = []Item{{Label: "New panel"}}
	tt.Frame()
	click(t, tt, "New panel")
	if f.selected != 0 {
		t.Fatal("new first tab was not selected")
	}
}

// 新增按钮曾被可伸缩区域推到远端；自然宽度时应紧随末项，溢出时仍独立可达。
func TestAddFollowsTabs(t *testing.T) {
	for _, placement := range []Placement{Top, Bottom, Left, Right} {
		for _, kind := range []Type{Line, Bar, Card, Segment, Highlight} {
			t.Run(fmt.Sprintf("%d/%d", placement, kind), func(t *testing.T) {
				f := fixture{opts: Options{Type: kind, Placement: placement, Closable: true, Addable: true}}
				f.opts.Layout = func(e ui.Element) {
					e.FillWidth()
					if f.opts.vertical() {
						e.Height(340)
					}
				}
				f.opts.Prefix = func(c *ui.Context) { ui.Button(c, "Before") }
				f.opts.Suffix = func(c *ui.Context) { ui.Button(c, "After") }
				f.items = []Item{{Label: "Alpha"}, {Label: "Beta"}}
				tt := f.tester(t, 700, 400)
				suffix := rect(t, tt, "After")
				for count := 2; count >= 0; count-- {
					f.items = f.items[:count]
					settle(tt)
					previous, role := "Before", ui.RoleButton
					if count > 0 {
						previous, role = f.items[count-1].Label, ui.RoleTab
					}
					info, ok := tt.AccessByRole(role, previous)
					if !ok {
						t.Fatalf("缺少前置控件 %q", previous)
					}
					last, add := info.Bounds, rect(t, tt, "Add tab")
					gap, size := add.X-last.X-last.W, add.W
					if f.opts.vertical() {
						gap, size = add.Y-last.Y-last.H, add.H
					}
					if gap < 0 || gap > size {
						t.Fatalf("新增未紧随末项：last=%+v add=%+v", last, add)
					}
					after := rect(t, tt, "After")
					if (!f.opts.vertical() && after.X != suffix.X) || (f.opts.vertical() && after.Y != suffix.Y) {
						t.Fatalf("后缀随页签数量移动：%+v -> %+v", suffix, after)
					}
					click(t, tt, "Add tab")
				}
				for i := range 15 {
					f.items = append(f.items, Item{Label: fmt.Sprintf("Long panel %d", i)})
				}
				f.selected = len(f.items) - 1
				tt.SetSize(420, 400)
				settle(tt)
				click(t, tt, "Long panel 14")
				add := rect(t, tt, "Add tab")
				last := rect(t, tt, "Long panel 14")
				tt.Scroll(last.X+last.W/2, last.Y+last.H/2, 0, -1000)
				settle(tt)
				if current := rect(t, tt, "Add tab"); current != add {
					t.Fatalf("滚动带走了新增按钮：%+v -> %+v", add, current)
				}
				click(t, tt, "Add tab")
				if f.added != 4 || f.selected != 14 || f.changed != 0 {
					t.Fatalf("added=%d selected=%d changed=%d", f.added, f.selected, f.changed)
				}
				if _, ok := tt.Find("More tabs"); !ok {
					t.Fatal("溢出后缺少更多菜单")
				}
			})
		}
	}
}

// 卡片关闭与新增共用命中尺寸，增减项和缩放后须保持对齐且不误触页签选择。
func TestCardActionsLayout(t *testing.T) {
	for _, placement := range []Placement{Top, Bottom, Left, Right} {
		for _, size := range []Size{Small, Medium, Large} {
			t.Run(fmt.Sprintf("%d/%d", placement, size), func(t *testing.T) {
				items := []Item{{Label: "Alpha"}, {Label: "Beta"}, {Label: "Gamma"}}
				f := fixture{opts: Options{Type: Card, Justify: Start, Placement: placement, Size: size, Closable: true, Addable: true}}
				f.opts.Layout = func(e ui.Element) {
					e.FillWidth()
					if f.opts.vertical() {
						e.Height(360)
					}
				}
				f.opts.Suffix = func(c *ui.Context) { ui.Button(c, "After") }
				tt := f.tester(t, 700, 420)
				for _, width := range []int{700, 540} {
					tt.SetSize(width, 420)
					settle(tt)
					suffix := rect(t, tt, "After")
					for _, count := range []int{3, 1, 0, 3} {
						f.items = items[:count]
						settle(tt)
						add, after := rect(t, tt, "Add tab"), rect(t, tt, "After")
						if (!f.opts.vertical() && math.Abs(float64(after.X-suffix.X)) > .5) || (f.opts.vertical() && math.Abs(float64(after.Y-suffix.Y)) > .5) {
							t.Fatalf("页签增减移动了后缀：%+v -> %+v", suffix, after)
						}
						if count > 0 {
							label := items[count-1].Label
							last, close := rect(t, tt, label), rect(t, tt, "Close tab: "+label)
							gap, extent := add.X-last.X-last.W, add.W
							if f.opts.vertical() {
								gap, extent = add.Y-last.Y-last.H, add.H
							}
							if gap < 0 || gap > extent {
								t.Fatalf("新增未紧随末项：tab=%+v add=%+v", last, add)
							}
							if close.X < last.X || close.Y < last.Y || close.X+close.W > last.X+last.W || close.Y+close.H > last.Y+last.H {
								t.Fatalf("关闭命中区越出页签：tab=%+v close=%+v", last, close)
							}
							if math.Abs(float64(close.W-add.W)) > .5 || math.Abs(float64(close.H-add.H)) > .5 {
								t.Fatalf("关闭与新增命中尺寸不一致：close=%+v add=%+v", close, add)
							}
							if !f.opts.vertical() && math.Abs(float64(close.Y+close.H/2-add.Y-add.H/2)) > .5 {
								t.Fatalf("关闭与新增没有垂直居中：close=%+v add=%+v", close, add)
							}
							before := len(f.closed)
							click(t, tt, "Close tab: "+label)
							if f.selected != 0 || len(f.closed) != before+1 || f.closed[before] != count-1 || f.changed != 0 {
								t.Fatalf("关闭误选或请求丢失：selected=%d closed=%v", f.selected, f.closed)
							}
						}
						before := f.added
						click(t, tt, "Add tab")
						if f.added != before+1 || f.changed != 0 {
							t.Fatal("新增请求丢失或误触页签切换")
						}
					}
				}
			})
		}
	}
}

// 不等长标题均分后仍可命中，关闭按钮在父容器收窄后保持可操作。
func TestFlexFillAndSlots(t *testing.T) {
	prefix, suffix := 0, 0
	f := fixture{items: []Item{{Label: "A"}, {Label: "A considerably longer label"}, {Label: "C"}}, opts: Options{Justify: Fill, Closable: true, Addable: true}}
	f.opts.Prefix = func(c *ui.Context) {
		if ui.Button(c, "Prefix action").Width(90).Clicked() {
			prefix++
		}
	}
	f.opts.Suffix = func(c *ui.Context) {
		if ui.Button(c, "Suffix action").Width(90).Clicked() {
			suffix++
		}
	}
	tt := f.tester(t, 700, 140)
	a, b, d := rect(t, tt, "A"), rect(t, tt, "A considerably longer label"), rect(t, tt, "C")
	if math.Abs(float64(a.W-b.W)) > 1 || math.Abs(float64(b.W-d.W)) > 1 {
		t.Fatalf("unequal cells: %+v %+v %+v", a, b, d)
	}
	click(t, tt, "C")
	if f.selected != 2 {
		t.Fatal("equal cell did not select")
	}
	tt.SetSize(430, 140)
	settle(tt)
	click(t, tt, "Close tab: A")
	if f.selected != 2 || !slices.Equal(f.closed, []int{0}) {
		t.Fatal("narrow close changed selection")
	}
	click(t, tt, "Prefix action")
	click(t, tt, "Suffix action")
	click(t, tt, "Add tab")
	if prefix != 1 || suffix != 1 || f.added != 1 || f.selected != 2 {
		t.Fatal("slot or add click reached tabs")
	}
}

// 自定义 Basis/Grow 在缩放时保留固定项宽度，剩余两项按比例分配。
func TestFlexMixed(t *testing.T) {
	f := fixture{items: []Item{{Label: "Fixed"}, {Label: "One"}, {Label: "Two"}}, opts: Options{Gap: new(float32(0))}}
	f.opts.TabLayout = func(e ui.Element, i int) {
		if i == 0 {
			e.Width(100).Basis(100).Grow(0).Shrink(0)
		} else {
			e.Padding(0).Grow(float32(i)).Basis(0).MinWidth(0)
		}
	}
	tt := f.tester(t, 600, 140)
	for _, width := range []int{600, 420} {
		tt.SetSize(width, 140)
		settle(tt)
		a, b, d := rect(t, tt, "Fixed"), rect(t, tt, "One"), rect(t, tt, "Two")
		if math.Abs(float64(a.W-100)) > 1 || math.Abs(float64(d.W-2*b.W)) > 1 {
			t.Fatalf("width=%d boxes %+v %+v %+v", width, a, b, d)
		}
		click(t, tt, "Two")
		if f.selected != 2 {
			t.Fatal("resized flex hit test failed")
		}
	}
}

// 更多菜单选中遮挡项也必须接受切换拦截，选中后滚入可见区域。
func TestOverflowMenu(t *testing.T) {
	for _, placement := range []Placement{Top, Left} {
		t.Run(fmt.Sprint(placement), func(t *testing.T) {
			f := fixture{opts: Options{Placement: placement, Layout: func(e ui.Element) { e.FillWidth().Height(130) }}}
			for i := range 12 {
				f.items = append(f.items, Item{Label: fmt.Sprintf("Panel %02d", i)})
			}
			allow := false
			f.opts.BeforeLeave = func(_, _ int) bool { return allow }
			tt := f.tester(t, 280, 180)
			click(t, tt, "More tabs")
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyEnter)
			settle(tt)
			if f.selected != 0 {
				t.Fatal("more menu bypassed guard")
			}
			allow = true
			click(t, tt, "More tabs")
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyEnter)
			settle(tt)
			if f.selected != 11 {
				t.Fatalf("more selected %d", f.selected)
			}
			click(t, tt, "Panel 11")
			tt.SetSize(220, 180)
			settle(tt)
			click(t, tt, "Panel 11")
		})
	}
}

// 滚轮与宿主按钮共用外部状态；坐标舍入曾误触自动定位，将手动滚动拉回已选项。
func TestExternalScrollState(t *testing.T) {
	for _, placement := range []Placement{Top, Left} {
		t.Run(fmt.Sprint(placement), func(t *testing.T) {
			var track ui.ScrollState
			f := fixture{opts: Options{Type: Card, Placement: placement, ScrollState: &track, KeepScrollbars: true}}
			for i := range 12 {
				f.items = append(f.items, Item{Label: fmt.Sprintf("Registers panel %02d", i)})
			}
			f.opts.Layout = func(e ui.Element) { e.Width(240).Height(180).Margin(0, 0, 0, 341.125) }
			f.opts.Suffix = func(c *ui.Context) {
				if ui.Button(c, "Scroll start").Clicked() {
					track.ScrollTo(0, 0, ui.Smooth)
				}
			}
			tt := f.tester(t, 650, 300)
			position := func() float32 {
				if f.opts.vertical() {
					return track.Y
				}
				return track.X
			}
			first := rect(t, tt, f.items[0].Label)
			tt.Scroll(first.X+12, first.Y+8, 0, 180)
			settle(tt)
			if position() < 170 || f.changed != 0 || f.selected != 0 {
				t.Fatalf("滚轮未写入共享状态或误选：x=%g y=%g selected=%d", track.X, track.Y, f.selected)
			}
			before := position()
			settle(tt)
			if math.Abs(float64(position()-before)) > 1 {
				t.Fatal("普通重绘将手动滚动拉回")
			}
			if !f.opts.vertical() {
				tt.Scroll(first.X+12, first.Y+8, 90, 0)
				settle(tt)
				if track.X < before+80 {
					t.Fatal("横向输入未使用共享滚动状态")
				}
			}
			click(t, tt, "Scroll start")
			if position() > 1 || f.changed != 0 {
				t.Fatal("宿主按钮未控制公共视口或误选页签")
			}
			f.selected = len(f.items) - 1
			settle(tt)
			if position() <= 0 {
				t.Fatal("程序切页未定位公共视口")
			}
			click(t, tt, f.items[f.selected].Label)
			f.opts.Layout = func(e ui.Element) { e.Width(200).Height(150).Margin(0, 0, 0, 341.125) }
			settle(tt)
			click(t, tt, f.items[f.selected].Label)
			click(t, tt, "More tabs")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyEnter)
			settle(tt)
			if f.selected != 0 || position() > 1 || f.changed != 1 {
				t.Fatal("更多菜单未同步选中项与外部视口")
			}
		})
	}
}

// 隐藏 Prefix 不应重新分配 Suffix 输入框身份，输入方向键也不得触发页签切换。
func TestSlotIdentityAndInput(t *testing.T) {
	query := ""
	calls := 0
	f := fixture{items: []Item{{Label: "Alpha"}, {Label: "Beta"}}}
	f.opts.BeforeLeave = func(_, _ int) bool { calls++; return true }
	f.opts.Prefix = func(c *ui.Context) { ui.Text(c, "Prefix") }
	f.opts.Suffix = func(c *ui.Context) { ui.TextInput(c.Key("search"), &query).Label("Search tabs").Width(160) }
	tt := f.tester(t, 600, 140)
	click(t, tt, "Search tabs")
	tt.Type("abc")
	tt.Key(0, ui.KeyLeft)
	if f.selected != 0 || calls != 0 || query != "abc" {
		t.Fatalf("input changed tabs: %d %d %q", f.selected, calls, query)
	}
	f.opts.Prefix = nil
	tt.Frame()
	tt.Type("X")
	if query != "abXc" {
		t.Fatalf("slot lost cursor/focus: %q", query)
	}
	f.selected = 1
	tt.Frame()
	tt.Type("Y")
	if query != "abXYc" {
		t.Fatalf("selection stole focus: %q", query)
	}
}

// 换行后操作仍落在正确项，重复消失/返回及样式切换不保留过期绘制句柄。
func TestWrapAndLifetime(t *testing.T) {
	f := fixture{items: []Item{{Label: "First panel"}, {Label: "Second panel"}, {Label: "Third panel"}}, opts: Options{Overflow: Wrap}}
	styled := -1
	f.opts.TabStyle = func(tab ui.Element, index int, selected bool) {
		if selected {
			styled = index
		}
		ink := ui.Hex("#6688AA")
		if tab.Hovered() {
			ink = ink.Alpha(.8)
		}
		tab.Border(1, ink).DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, ink, 0)
		})
	}
	tt := f.tester(t, 220, 240)
	click(t, tt, "Third panel")
	if f.selected != 2 {
		t.Fatal("wrapped hit did not select")
	}
	tt.Key(0, ui.KeyHome)
	if f.selected != 0 {
		t.Fatal("wrapped keys did not select")
	}
	for _, kind := range []Type{Line, Bar, Card, Segment, Highlight} {
		f.opts.Type = kind
		f.opts.Overflow = Scroll
		f.hidden = true
		tt.Frame()
		tt.Advance(time.Second)
		f.hidden = false
		settle(tt)
		tt.SetSize(500, 240)
		settle(tt)
		click(t, tt, "Second panel")
		tt.Move(5, 5)
		tt.Frame()
		tt.Advance(time.Second)
		if f.selected != 1 || styled != f.selected {
			t.Fatal("恢复后的选择或同步样式状态错误")
		}
		f.selected = 0
		tt.Frame()
	}
}

// 固定插槽在横向/纵向滚动后仍可命中，不经过切换拦截。
func TestOverflowSlots(t *testing.T) {
	for _, placement := range []Placement{Top, Left} {
		t.Run(fmt.Sprint(placement), func(t *testing.T) {
			prefix, suffix, guards := 0, 0, 0
			f := fixture{opts: Options{Placement: placement, Layout: func(e ui.Element) { e.FillWidth().Height(220) }}}
			for i := range 10 {
				f.items = append(f.items, Item{Label: fmt.Sprintf("Long panel %d", i)})
			}
			f.opts.Prefix = func(c *ui.Context) {
				if ui.Button(c, "Before").Clicked() {
					prefix++
				}
			}
			f.opts.Suffix = func(c *ui.Context) {
				if ui.Button(c, "After").Clicked() {
					suffix++
				}
			}
			f.opts.BeforeLeave = func(_, _ int) bool { guards++; return true }
			tt := f.tester(t, 320, 260)
			r := rect(t, tt, "Long panel 0")
			tt.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 500)
			settle(tt)
			click(t, tt, "Before")
			click(t, tt, "After")
			if prefix != 1 || suffix != 1 || guards != 0 || f.selected != 0 {
				t.Fatal("scrolling or slot actions reached tab selection")
			}
		})
	}
}

// 纵向 Wrap 必须在有界高度里换列，方向键和关闭命中仍按原索引工作。
func TestVerticalWrap(t *testing.T) {
	f := fixture{opts: Options{Placement: Left, Overflow: Wrap, Closable: true, Layout: func(e ui.Element) { e.FillWidth().Height(80) }}}
	for i := range 5 {
		f.items = append(f.items, Item{Label: fmt.Sprintf("Tab %d", i)})
	}
	tt := f.tester(t, 600, 160)
	first, last := rect(t, tt, "Tab 0"), rect(t, tt, "Tab 4")
	if last.X <= first.X {
		t.Fatalf("tabs did not wrap into columns: %+v %+v", first, last)
	}
	click(t, tt, "Tab 4")
	tt.Key(0, ui.KeyHome)
	if f.selected != 0 {
		t.Fatal("wrapped column keyboard selection failed")
	}
	click(t, tt, "Close tab: Tab 4")
	if !slices.Equal(f.closed, []int{4}) || f.selected != 0 {
		t.Fatal("wrapped column close selected the tab")
	}
}

// None 裁切不显示更多；自定义最小尺寸超限时 Scroll 仍保留关闭操作。
func TestOverflowPolicies(t *testing.T) {
	f := fixture{items: []Item{{Label: "Alpha"}, {Label: "Beta"}, {Label: "Gamma"}}, opts: Options{Overflow: None}}
	f.opts.TabLayout = func(e ui.Element, _ int) { e.Width(150).Shrink(0) }
	tt := f.tester(t, 260, 160)
	if _, ok := tt.Find("More tabs"); ok {
		t.Fatal("None displayed overflow menu")
	}
	f.opts.Overflow, f.opts.Justify, f.opts.Closable = Scroll, Fill, true
	f.opts.TabLayout = func(e ui.Element, _ int) { e.MinWidth(150) }
	f.selected = 2
	settle(tt)
	click(t, tt, "Close tab: Gamma")
	if f.selected != 2 || !slices.Equal(f.closed, []int{2}) {
		t.Fatal("minimum-size overflow lost close action")
	}
	if _, ok := tt.Find("More tabs"); !ok {
		t.Fatal("minimum-size overflow has no menu")
	}
}

// 纵向等分按高度而非标题长度分配；禁用项不响应关闭。
func TestVerticalFill(t *testing.T) {
	f := fixture{items: []Item{{Label: "A"}, {Label: "Long panel title", Disabled: true}, {Label: "C"}}, opts: Options{Placement: Right, Justify: Fill, Closable: true, Layout: func(e ui.Element) { e.Width(240).Height(210) }}}
	tt := f.tester(t, 300, 240)
	a, b, d := rect(t, tt, "A"), rect(t, tt, "Long panel title"), rect(t, tt, "C")
	if math.Abs(float64(a.H-b.H)) > 1 || math.Abs(float64(b.H-d.H)) > 1 {
		t.Fatalf("unequal vertical cells: %+v %+v %+v", a, b, d)
	}
	r := rect(t, tt, "Close tab: Long panel title")
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	if len(f.closed) != 0 || f.selected != 0 {
		t.Fatal("disabled tab responded to close")
	}
	click(t, tt, "C")
	if f.selected != 2 {
		t.Fatal("vertical fill hit failed")
	}
}

// 可选渲染只供人工检查，不把装饰像素当成行为断言。
func TestFrames(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("MM_FRAMES 未设置")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, placement := range []Placement{Top, Bottom, Left, Right} {
		overflow, title := Scroll, "Registers"
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(16).Gap(14).Children(func() {
				for _, kind := range []Type{Line, Bar, Card, Segment, Highlight} {
					selected := 1
					Tabs(c.Key(kind), &selected, []Item{{Label: "Overview"}, {Label: title, Badge: "12"}, {Label: "History"}}, Options{Type: kind, Placement: placement, Overflow: overflow, Closable: true, Addable: true, Layout: func(e ui.Element) {
						e.FillWidth()
						if placement == Left || placement == Right {
							e.Height(300)
						}
					}, Prefix: func(c *ui.Context) { ui.Text(c, "Device") }, Suffix: func(c *ui.Context) { ui.Button(c, "Refresh") }})
				}
			})
		}, 780, 1700, ui.TesterOptions{Now: time.Unix(0, 0)})
		settle(tt)
		saveFrame(t, tt, filepath.Join(dir, fmt.Sprintf("tabsx-%d.png", placement)))
		overflow, title = Wrap, "Registers with a long descriptive label"
		tt.SetDark(true)
		tt.SetScale(1.5)
		tt.SetSize(520, 1700)
		settle(tt)
		saveFrame(t, tt, filepath.Join(dir, fmt.Sprintf("tabsx-dark-wrap-%d.png", placement)))
	}
}

// saveFrame 只供可选的人工渲染检查使用。
func saveFrame(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, tt.Image())
	closeErr := file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}
