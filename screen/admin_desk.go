package screen

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/appkit"
	"github.com/barryzxy/iotgo-mygo/data"
	"github.com/barryzxy/iotgo-mygo/form"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/navigation"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeskSection 是侧栏的一个入口：Key 是它在窗口里的名字（切换时那条滑动的底色靠它
// 认出同一个入口），Label 给人看，Icon 是库内图标名。
type DeskSection struct {
	Key   string
	Label string
	Icon  string
}

// AdminDeskOptions 是一整台管理台的料：侧栏入口、页眉的搜索、侧栏下的筛选、
// 正文的表与分页。数据一律由宿主递指针与 func() 进来——页不猜有几行，也不自己翻页。
type AdminDeskOptions struct {
	Title string
	// Summary 是标题下面那句，条数由宿主按筛选后的结果填。
	Summary string
	// Nav 是侧栏那一列的无障碍名。
	Nav      string
	Sections []DeskSection
	// Section 是宿主当前站在哪个入口上（下标）。
	Section *int
	// Search 与 Filters 是工具条那两只宿主指针：搜索词与已选筛选项。
	// 搜索框自己吃掉 Search，本页不再镜像第二次（同一指针镜像两次会各回灌各的）。
	Search     *string
	SearchHint string
	Filters    *[]form.Filter
	Facets     []form.Facet
	Clear      string
	// Table 是表的无障碍名；Columns、Rows、Cell 与 data.Table 同一个形状。
	Table   string
	Columns []data.Column
	Rows    int
	Cell    func(row, col int)
	Sort    *ui.SortOrder
	Chosen  *int
	Picked  func(row int)
	Empty   string
	// Page 与 Pages 是分页那两颗：页码指针（从 1 数）与总页数。
	Page  *int
	Pages int
	// PageWord 给 Pagination 命名一颗页面（含一个 %d），Footer 是右下角那句条数。
	PageWord string
	Footer   string
}

// AdminDesk 是一页后台管理台：左边入口与筛选，右边一句摘要、一张表、底下一横分页。
// 开窗、装主题、翻页取数都还是宿主的活——本页只把这几件摆成一直在用的那个形状。
func AdminDesk(o AdminDeskOptions) (root ui.Element) {
	def(&o.Title, "Admin desk")
	def(&o.Nav, "Sections")
	def(&o.Clear, "Clear filters")
	def(&o.Table, "Records")
	def(&o.PageWord, "Page %d")
	if o.Section == nil || o.Search == nil || o.Filters == nil || o.Page == nil {
		panic("screen: AdminDesk needs a section, a query, a filter list and a page")
	}
	if len(o.Sections) == 0 || len(o.Columns) == 0 || o.Cell == nil {
		panic("screen: AdminDesk needs sections, columns and a cell drawer")
	}
	for i, sc := range o.Sections {
		if sc.Key == "" || sc.Label == "" || sc.Icon == "" {
			panic(fmt.Sprintf("screen: AdminDesk section %d needs a key, a label and an icon", i))
		}
	}
	if *o.Section < 0 || *o.Section >= len(o.Sections) {
		panic(fmt.Sprintf("screen: AdminDesk section %d of %d", *o.Section, len(o.Sections)))
	}
	// 页码从 1 数（navigation.Pagination 就是这么认的），越界先在这里拦下：
	// 报「AdminDesk 的 page」比报隔壁包那句 panic 好认。
	o.Pages = pos(o.Pages, 1)
	if *o.Page < 1 || *o.Page > o.Pages {
		panic(fmt.Sprintf("screen: AdminDesk page %d of %d", *o.Page, o.Pages))
	}
	// 侧栏选中那条底色要在行间滑动，而 appkit.NavItem 认的是父容器的 ID，所以这座
	// 容器先立起来再取号：children 的体只跑装配那一轮，号得在那之前拿到。
	rail := ui.Column().Style(s.Width(s.Fill), s.Gap(deskGap())).Role(ui.RoleList).Label(o.Nav)
	group := rail.ID()
	here := kit.MirrorPtr(o.Section)
	return layout.HolyGrail(layout.HolyGrailSlots{
		Header: func() { deskHead(o) },
		Nav:    func() { rail.Children(func() { deskRail(o, group, here) }) },
		Main:   func() { deskMain(o) },
	})
}

// deskHead 画页眉那横：标题、一句摘要，末端是搜索位。搜索位画在 PageHeader 的
// Actions 里，整横的版式仍归 layout.PageHeader；它吃裸指针，所以宿主在别处改了
// Search，框里也跟着换。
func deskHead(o AdminDeskOptions) {
	t := ui.Untrack(ui.Current().Theme)
	layout.PageHeader(o.Title, layout.PageHeaderOptions{Subtitle: o.Summary, Actions: func() {
		input.SearchField(o.Search, input.SearchFieldOptions{Placeholder: o.SearchHint}).
			Style(s.Width(t.Space(48))).Key(o.Title + "/search")
	}})
}

// deskRail 画侧栏：入口一列、一道分隔、底下是筛选面板。整列包在 DynamicOn 里，
// 因为 appkit.NavItem 的 selected 是装配那一眼读的值——按下另一行才重画这一列。
func deskRail(o AdminDeskOptions, group uint64, here *ui.Signal[int]) {
	ui.DynamicOn(here.Get, func(active int) {
		for i, sc := range o.Sections {
			appkit.NavItem(sc.Key, sc.Label, sc.Icon, i == active, group).OnClick(func() {
				// 只写这支镜像信号：下一拍它落进宿主的 *int，宿主因此去取那一节的数。
				here.Set(i)
			})
		}
	})
	layout.Divider(layout.DividerOptions{})
	form.FilterPanel(o.Facets, o.Filters, form.FilterPanelOptions{Clear: o.Clear})
}

// deskMain 画正文：一张表撑满，底下一横分页。表与分页都不另存状态——行序、选中行、
// 页码全在宿主指针上；翻页之后重画这一段，因为 Cell 递进来的还是宿主那批新行。
func deskMain(o AdminDeskOptions) {
	t := ui.Untrack(ui.Current().Theme)
	page := kit.MirrorPtr(o.Page)
	ui.DynamicOn(page.Get, func(at int) {
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(t.Space(2))).Children(func() {
			data.Table(o.Table, o.Columns, o.Rows, o.Sort, o.Cell, data.TableOptions{
				Empty: o.Empty, Chosen: o.Chosen, Picked: o.Picked,
			}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				if o.Footer != "" {
					kit.Muted(o.Footer).Style(s.Grow(1), s.MinWidth(0), s.FontSize(t.Rem(0.78)))
				}
				navigation.Pagination(o.Nav, o.Page, o.Pages, navigation.PaginationOptions{Page: o.PageWord})
			})
		})
	})
}

// deskGap 取一列行距：HolyGrail 的槽自己带 gap，这里只把侧栏那几行贴紧一点。
func deskGap() float32 {
	return ui.Untrack(ui.Current().Theme).Space(0.5)
}
