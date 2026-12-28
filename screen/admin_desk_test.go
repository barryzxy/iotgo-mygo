package screen

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/data"
	"github.com/barryzxy/iotgo-mygo/form"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// deskOptions 拼一台最小的管理台：三个入口、两列两行、三页。每只状态都是测试自己
// 持有的宿主变量——页画完就该能被点着，点完读的还是这些字段。
func deskOptions(section *int, page *int, filters *[]form.Filter, search *string) AdminDeskOptions {
	return AdminDeskOptions{
		Sections: []DeskSection{
			{Key: "dev", Label: "Devices", Icon: "hard-drive"},
			{Key: "ops", Label: "Operators", Icon: "users"},
			{Key: "net", Label: "Links", Icon: "plug"},
		},
		Section:    section,
		Search:     search,
		Filters:    filters,
		Facets:     []form.Facet{{Title: "State", Options: []string{"Online", "Offline"}, Counts: []int{2, 1}}},
		Table:      "Devices",
		Columns:    []data.Column{{Title: "Name", Width: 180}, {Title: "State", Width: 120}},
		Rows:       2,
		Cell:       func(row, col int) { ui.Textf("row %d col %d", row, col) },
		Page:       page,
		Pages:      3,
		SearchHint: "Find a device",
	}
}

// 点侧栏一行写回的是宿主的下标，而那一列重画才换得了高亮：断的是数，不是屏上的字。
func TestAdminDeskSections(t *testing.T) {
	section, page, search := 0, 1, ""
	filters := []form.Filter{}
	tt := uitest.Open(t, uitest.Padded(func() {
		AdminDesk(deskOptions(&section, &page, &filters, &search))
	}), 1100, 700)
	uitest.Click(t, tt, "Operators")
	tt.Advance(20 * time.Millisecond)
	if section != 1 {
		t.Errorf("section = %d，想要 1", section)
	}
	uitest.Rests(t, tt, "AdminDesk sections")
}

// 翻页写回宿主页码，正文那一块跟着重画：表还在那儿，行是宿主换的那批。
func TestAdminDeskPages(t *testing.T) {
	section, page, search := 0, 1, ""
	filters := []form.Filter{}
	tt := uitest.Open(t, uitest.Padded(func() {
		AdminDesk(deskOptions(&section, &page, &filters, &search))
	}), 1100, 700)
	uitest.Click(t, tt, "Page 3")
	tt.Advance(20 * time.Millisecond)
	if page != 3 {
		t.Errorf("page = %d，想要 3", page)
	}
	if !tt.HasExactText("row 1 col 1") {
		t.Errorf("翻完页表体没了：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "AdminDesk pages")
}

// 勾一条筛选写回宿主的已选清单：筛选面板归 form，页只是把它摆在侧栏下面。
func TestAdminDeskFilters(t *testing.T) {
	section, page, search := 0, 1, ""
	filters := []form.Filter{}
	tt := uitest.Open(t, uitest.Padded(func() {
		AdminDesk(deskOptions(&section, &page, &filters, &search))
	}), 1100, 700)
	uitest.Click(t, tt, "Online")
	tt.Advance(20 * time.Millisecond)
	if len(filters) != 1 || filters[0].Option != "Online" {
		t.Errorf("filters = %v，想要一条 Online", filters)
	}
	uitest.Rests(t, tt, "AdminDesk filters")
}

// 四只指针缺任何一只，页就没有「现在站在哪、翻到第几页」这件事：当场说清。
func TestAdminDeskNeedsState(t *testing.T) {
	uitest.Panics(t, "screen: AdminDesk needs a section, a query, a filter list and a page", func() {
		ui.Render(func() {
			section := 0
			AdminDesk(AdminDeskOptions{Section: &section})
		}, 1100, 700, 1)
	})
}

// 页码从 1 数：越界由本页挡下，而不是让隔壁包那句 panic 顶上来。
func TestAdminDeskKeepsPage(t *testing.T) {
	uitest.Panics(t, "screen: AdminDesk page 7 of 3", func() {
		ui.Render(func() {
			section, page, search := 0, 7, ""
			filters := []form.Filter{}
			AdminDesk(deskOptions(&section, &page, &filters, &search))
		}, 1100, 700, 1)
	})
}
