package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fixture 是一份够用的目录：一个带两节的大分类，一个只挂散装工具的大分类
// （Group.Tools 会展开成与它同名的那一节），外加一节里什么都没有的那种空档。
func fixture() []Group {
	return []Group{
		{ID: "grp-a", Name: "Alpha", Sections: []Section{
			{ID: "a1", Name: "Alpha one", Tools: []Tool{
				{ID: "text", Name: "Text pane", Description: "Draws the first pane",
					Icon: "binary", Build: func() { ui.Text("pane a1") }},
				{ID: "other", Name: "Other pane", Description: "Draws the second pane",
					Build: func() { ui.Text("pane a2") }},
			}},
			{ID: "a2", Name: "Alpha two", Tools: []Tool{
				{ID: "fill", Name: "Filling pane", Keywords: []string{"scroll"}, Fill: true,
					Build: func() { ui.Text("pane b1") }},
			}},
			{ID: "a3", Name: "Alpha empty"},
		}},
		{ID: "grp-b", Name: "Bravo", Tools: []Tool{
			{ID: "loose", Name: "Bravo pane", Description: "Draws the loose pane",
				Build: func() { ui.Text("pane c1") }},
		}},
	}
}

func find(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r
}

// missing 断言某个名字压根没画出来，用于「没给插槽就不该有那颗」这类反向检查。
func missing(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if _, ok := tt.Find(s); ok {
		t.Errorf("%q shown, want it absent in %q", s, tt.Texts())
	}
}

func click(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatalf("click %q: %v", s, err)
	}
	tt.Frame()
}

// typeInto 把词敲进搜索框。先点一下拿焦点：Tab 键序从这里数不准，
// 左栏的分节行比搜索框先建，焦点组会把它排在前面。
func typeInto(t *testing.T, tt *ui.Tester, s, text string) {
	t.Helper()
	click(t, tt, s)
	tt.Type(text)
	tt.Frame()
}

func panics(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	fn()
}

func render(view func()) { ui.Render(view, 400, 600, 1) }

// settles 让入场动画跑完：分节行与工具行的底色是 AnimateColorTo，
// 没停就点会量到中间态。
func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if tt.Animating() {
		t.Errorf("%s still moving", what)
	}
}

// page 起一扇装好工具箱的窗口，把宿主那两根指针交回给用例。
func page(t *testing.T, section, tool *string, groups []Group, o PageOptions) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() { Page(section, tool, groups, o) }, 1200, 760)
	settles(t, tt, "tmaitools page")
	return tt
}
