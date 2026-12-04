package kit

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
)

// tester 使用固定时钟，让等待、动画和到期行为可重复验证。
func tester(view func(*ui.Context)) *ui.Tester {
	return ui.NewTesterWith(view, 640, 480, ui.TesterOptions{Now: time.Unix(0, 0)})
}

// click 对真实输入失败立即报错，额外构建轮验证事件不会重复消费。
func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

// 选择器必须写回模型且仅上报一次，程序改值和重复选择不能冒充用户变更。
func TestChooseWritesBack(t *testing.T) {
	selected, changes := "one", 0
	tt := tester(func(c *ui.Context) {
		ui.Row(c).FillWidth().Children(func() {
			if Choose(c.Key("pick"), "Pick", &selected, []string{"one", "two"}, func(s string) string { return s }, ChooseOptions{}) {
				changes++
			}
		})
	})
	tt.Frame()
	click(t, tt, "Pick")
	click(t, tt, "two")
	for range 3 {
		tt.Frame()
	}
	if selected != "two" || changes != 1 {
		t.Fatalf("选择未准确写回：%q / %d", selected, changes)
	}
	click(t, tt, "Pick")
	click(t, tt, "two")
	selected = "one"
	tt.Frame()
	if changes != 1 {
		t.Fatal("重复选择或程序改值重复上报")
	}
}

// 搜索过滤必须约束键盘选择；更换译文、关闭和重开不应丢失指定 Key 的搜索词。
func TestChooseSearchAndIdentity(t *testing.T) {
	selected, query, label, changes := "alpha", "", "Pick", 0
	tt := tester(func(c *ui.Context) {
		ui.Row(c).FillWidth().Children(func() {
			if Choose(c.Key("stable-pick"), label, &selected, []string{"alpha", "Beta", "gamma"}, func(s string) string { return s }, ChooseOptions{
				Width: 180, Search: true, Query: &query, SearchLabel: "Search choices", Placeholder: "Filter", EmptyText: "No match",
			}) {
				changes++
			}
		})
	})
	tt.Frame()
	click(t, tt, "Pick")
	click(t, tt, "Search choices")
	tt.Type(" BE ")
	label = "选择"
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if selected != "Beta" || changes != 1 || query != " BE " {
		t.Fatalf("过滤或身份丢失：%q / %q / %d", selected, query, changes)
	}
	click(t, tt, "选择")
	query = "no-such-value"
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if selected != "Beta" || changes != 1 {
		t.Fatal("空搜索结果选中了隐藏项")
	}
	tt.Key(0, ui.KeyEscape)
	query = "gamma"
	tt.Frame()
	click(t, tt, "选择")
	click(t, tt, "gamma")
	if selected != "gamma" || changes != 2 {
		t.Fatal("重开选择器后没有恢复过滤和写回")
	}
}

// BusyButton 在忙碌时阻止鼠标和键盘重复提交，恢复后保留可用的原生输入。
func TestBusyButtonBlocksSubmission(t *testing.T) {
	busy, calls := false, 0
	tt := tester(func(c *ui.Context) {
		ui.Row(c.Key("submit")).Children(func() {
			if BusyButton(c, "Submit", components.ButtonPrimary, busy).Clicked() {
				calls++
			}
		})
	})
	tt.Frame()
	click(t, tt, "Submit")
	busy = true
	tt.Frame()
	r, ok := tt.Find("Submit")
	if !ok {
		t.Fatal("忙碌按钮缺少可访问名称")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if calls != 1 {
		t.Fatal("忙碌按钮重复提交")
	}
	busy = false
	tt.Frame()
	click(t, tt, "Submit")
	if calls != 2 {
		t.Fatal("忙碌结束后无法再次提交")
	}
}

// 两次确认必须在同一时间窗口内完成；到期、禁用或忙碌应撤销旧确认。
func TestHoldDangerGate(t *testing.T) {
	var state ConfirmState
	var options ConfirmOptions
	calls := 0
	tt := tester(func(c *ui.Context) {
		if HoldDanger(c.Key("danger"), "Delete", "Confirm deletion", &state, options) {
			calls++
		}
	})
	tt.Frame()
	click(t, tt, "Delete")
	if !state.Armed() || calls != 0 {
		t.Fatal("第一次点击执行了危险动作或没有进入待确认")
	}
	tt.Advance(6 * time.Second)
	tt.Frame()
	if state.Armed() || calls != 0 {
		t.Fatal("过期确认仍然有效")
	}
	click(t, tt, "Delete")
	click(t, tt, "Confirm deletion")
	for range 3 {
		tt.Frame()
	}
	if state.Armed() || calls != 1 {
		t.Fatal("有效确认没有恰好执行一次")
	}
	for _, blocked := range []ConfirmOptions{{Disabled: true}, {Busy: true}} {
		click(t, tt, "Delete")
		options = blocked
		tt.Frame()
		if state.Armed() {
			t.Fatal("不可用控件保留了之前的确认")
		}
		options = ConfirmOptions{}
		tt.Frame()
		click(t, tt, "Delete")
		if !state.Armed() || calls != 1 {
			t.Fatal("重新启用后绕过第一次确认")
		}
		state.Reset()
		tt.Frame()
	}
}

// 普通/弹窗分段控件反复离场后仍可键盘切换，程序切页不能抢走输入框焦点。
func TestSegmentedLifetime(t *testing.T) {
	for _, draw := range []func(*ui.Context, *int, ...string) bool{Segmented, DialogSegmented} {
		selected, changes, open, query := 0, 0, true, ""
		tt := tester(func(c *ui.Context) {
			components.Dialog(c.Key("dialog"), &open, components.DialogOptions{Label: "Mode dialog"}, func(panel ui.Element) {
				panel.Width(400)
				if draw(c.Key("mode"), &selected, "One", "Two", "Three") {
					changes++
				}
				ui.TextInput(c.Key("query"), &query).Label("Query")
				ui.Row(c.Key("dismiss")).Children(func() {
					if Button(c, "Dismiss", components.ButtonSecondary).Clicked() {
						open = false
					}
				})
			})
		})
		for round := range 3 {
			selected, open = 0, true
			tt.Frame()
			tt.Advance(time.Second)
			click(t, tt, "Two")
			tt.Key(0, ui.KeyLeft)
			tt.Frame()
			if selected != 0 || changes != (round+1)*2 {
				t.Fatal("鼠标/键盘切换丢失或重复上报")
			}
			click(t, tt, "Query")
			tt.Type("x")
			selected = 2
			tt.Frame()
			tt.Type("y")
			if query != strings.Repeat("xy", round+1) || changes != (round+1)*2 {
				t.Fatal("程序切页抢走了输入焦点或上报了用户事件")
			}
			click(t, tt, "Dismiss")
			for range 8 {
				tt.Advance(30 * time.Millisecond)
				tt.Frame()
			}
		}
	}
}

// 横向带溢出时消费普通滚轮，不溢出时把滚轮交给外层纵向页面。
func TestHorizontalWheelRouting(t *testing.T) {
	var outer, inner ui.ScrollState
	width := float32(900)
	tt := tester(func(c *ui.Context) {
		ui.Scroll(c.Key("outer")).Fill().TrackScroll(&outer).Children(func() {
			HScroll(c.Key("strip"), &inner).Label("Strip").Width(280).Height(60).Shrink(0).Children(func() {
				ui.Box(c).Width(width).Height(40).Shrink(0)
			})
			ui.Box(c).Height(1200).Shrink(0)
		})
	})
	tt.Frame()
	tt.Scroll(20, 20, 0, 100)
	tt.Advance(time.Second)
	if inner.X < 90 || outer.Y != 0 {
		t.Fatalf("横向溢出没有正确消费滚轮：%g / %g", inner.X, outer.Y)
	}
	width = 100
	tt.Frame()
	tt.Scroll(20, 20, 0, 100)
	tt.Advance(time.Second)
	if outer.Y <= 0 {
		t.Fatal("不溢出的横向带吞掉了页面滚轮")
	}
}

// 降序比较曾可能因负数取反溢出而失序，且相等键必须保持输入顺序。
func TestSortRowsStableAndExtremeComparator(t *testing.T) {
	type row struct{ key, id int }
	rows := []row{{1, 10}, {3, 30}, {1, 11}, {2, 20}}
	state := components.TableVirtualizedState{Sort: &ui.SortOrder{Column: "key", Descending: true}}
	SortRows(&state, rows, func(column string, a, b row) int {
		if column != "key" {
			t.Fatalf("错误排序列：%q", column)
		}
		if a.key < b.key {
			return math.MinInt
		}
		if a.key > b.key {
			return math.MaxInt
		}
		return 0
	})
	if !slices.Equal(rows, []row{{3, 30}, {2, 20}, {1, 10}, {1, 11}}) {
		t.Fatalf("排序或稳定性错误：%v", rows)
	}
}
