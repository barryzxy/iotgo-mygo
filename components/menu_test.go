package components

// menu_test.go 管两件事：条目「看得见的是哪些」（隐藏项与分隔线的纯逻辑），
// 以及点完一次到底把谁交回给宿主（含子菜单与禁用项）。菜单长什么样、
// 快捷键文案怎么写一概不断言。

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

func TestPlanMenuSeparatesSections(t *testing.T) {
	// 分隔线只属于「看得见的两项之间」：隐藏项既不该把自己那行留下，
	// 也不该在它的位置留下孤线，整组隐藏时更不该在首尾多出线。
	cases := []struct {
		name  string
		items []MenuItemSpec
		want  []MenuRow
	}{
		{
			name: "分组变化处插一条",
			items: []MenuItemSpec{
				{Label: "复制", Section: "edit"},
				{Label: "粘贴", Section: "edit"},
				{Label: "删除", Section: "danger"},
			},
			want: []MenuRow{
				{Item: MenuItemSpec{Label: "复制", Section: "edit"}},
				{Item: MenuItemSpec{Label: "粘贴", Section: "edit"}},
				{Separator: true},
				{Item: MenuItemSpec{Label: "删除", Section: "danger"}},
			},
		},
		{
			name: "隐藏项不留分隔线",
			items: []MenuItemSpec{
				{Label: "在线", Section: "view"},
				{Label: "仅管理员", Section: "admin", Hidden: true},
				{Label: "导出", Section: "file"},
			},
			// admin 组一个都不剩，视图与文件之间照旧只有一条线。
			want: []MenuRow{
				{Item: MenuItemSpec{Label: "在线", Section: "view"}},
				{Separator: true},
				{Item: MenuItemSpec{Label: "导出", Section: "file"}},
			},
		},
		{
			name: "隐藏首尾不补线",
			items: []MenuItemSpec{
				{Label: "隐藏组", Section: "a", Hidden: true},
				{Label: "在线", Section: "b"},
			},
			want: []MenuRow{{Item: MenuItemSpec{Label: "在线", Section: "b"}}},
		},
		{
			name:  "没分组就连着排",
			items: []MenuItemSpec{{Label: "9600"}, {Label: "19200"}},
			want: []MenuRow{
				{Item: MenuItemSpec{Label: "9600"}},
				{Item: MenuItemSpec{Label: "19200"}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := PlanMenu(tc.items)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("排出来是 %+v，想要 %+v", got, tc.want)
			}
		})
	}
}

func TestMenuReportsChosenItem(t *testing.T) {
	// 宿主要的是 ID 而不是 Label：翻译改了、同一项在运行/停止之间换文字，
	// 处理逻辑不该跟着断。
	items := []MenuItemSpec{
		{ID: "sort-addr", Label: "按从站地址"},
		{ID: "sort-name", Label: "按设备名称"},
	}
	var chosen string
	tt := newTester(t, column(func(c *ui.Context) {
		if id := Menu(c, "排序", items, MenuProps{}); id != "" {
			chosen = id
		}
	}))
	click(t, tt, "排序")
	if tt.Menu() == nil {
		t.Fatalf("点了下拉却没开出菜单: %v", tt.Texts())
	}
	if err := tt.ChooseMenuItem("按设备名称"); err != nil {
		t.Fatalf("选中菜单项失败: %v", err)
	}
	settle(tt)
	if chosen != "sort-name" {
		t.Fatalf("交回宿主的是 %q，想要 sort-name", chosen)
	}
}

func TestMenuHiddenItemIsUnreachable(t *testing.T) {
	// 权限不够的项根本不该出现在菜单里——只把它置灰等于把功能名告诉所有人。
	items := []MenuItemSpec{
		{ID: "export", Label: "导出点表"},
		{ID: "factory", Label: "恢复出厂", Hidden: true},
	}
	var chosen string
	tt := newTester(t, column(func(c *ui.Context) {
		if id := Menu(c, "操作", items, MenuProps{}); id != "" {
			chosen = id
		}
	}))
	click(t, tt, "操作")
	if tt.Menu() == nil {
		t.Fatal("点了下拉却没开出菜单")
	}
	if err := tt.ChooseMenuItem("恢复出厂"); err == nil {
		t.Fatal("隐藏的项还能被选中")
	}
	if chosen != "" {
		t.Fatalf("没选中任何项却交回了 %q", chosen)
	}
	// 选空了菜单仍然开着，再点触发件只会把它关掉；先收干净再验下一项。
	tt.CloseMenu()
	settle(tt)
	// 看得见的项照旧能选。
	click(t, tt, "操作")
	if err := tt.ChooseMenuItem("导出点表"); err != nil {
		t.Fatalf("没隐藏的项也选不中了: %v", err)
	}
	settle(tt)
	if chosen != "export" {
		t.Fatalf("交回宿主的是 %q，想要 export", chosen)
	}
}

func TestMenuSubmenuReportsChosenItem(t *testing.T) {
	// 子菜单里的项跟外层走同一条 return：宿主不该关心它嵌了几层。
	items := []MenuItemSpec{{
		ID:    "write",
		Label: "写入寄存器",
		Submenu: []MenuItemSpec{
			{ID: "write-0", Label: "从站 1"},
			{ID: "write-1", Label: "从站 2"},
		},
	}}
	var chosen string
	tt := newTester(t, column(func(c *ui.Context) {
		if id := Menu(c, "下发", items, MenuProps{}); id != "" {
			chosen = id
		}
	}))
	click(t, tt, "下发")
	if err := tt.ChooseMenuItem("写入寄存器", "从站 2"); err != nil {
		t.Fatalf("选子菜单项失败: %v", err)
	}
	settle(tt)
	if chosen != "write-1" {
		t.Fatalf("交回宿主的是 %q，想要 write-1", chosen)
	}
}

func TestMenuDisabledItemIsNotChosen(t *testing.T) {
	// 禁用项（还没连上串口时的「读取」）选不中，也不该报给宿主。
	items := []MenuItemSpec{{ID: "read", Label: "读取当前值", Disabled: true}}
	var chosen string
	tt := newTester(t, column(func(c *ui.Context) {
		if id := Menu(c, "采集", items, MenuProps{}); id != "" {
			chosen = id
		}
	}))
	click(t, tt, "采集")
	_ = tt.ChooseMenuItem("读取当前值")
	settle(tt)
	if chosen != "" {
		t.Fatalf("禁用项被报成了 %q", chosen)
	}
}

func TestRowMenuOpensOnRightClick(t *testing.T) {
	// 表格行的右键菜单：左键是选中行，右键才是操作，两者不能互相抢。
	items := []MenuItemSpec{{ID: "rename", Label: "重命名"}}
	var chosen string
	tt := newTester(t, column(func(c *ui.Context) {
		row := ui.Row(c).MinHeight(40).Label("设备行").Background(ui.Transparent)
		row.Children(func() { ui.Text(c, "网关 1") })
		if id := RowMenu(c, row, items, MenuProps{}); id != "" {
			chosen = id
		}
	}))
	if err := tt.RightClick("设备行"); err != nil {
		t.Fatalf("右键失败: %v", err)
	}
	settle(tt)
	if tt.Menu() == nil {
		t.Fatalf("右键没开出菜单: %v", tt.Texts())
	}
	if err := tt.ChooseMenuItem("重命名"); err != nil {
		t.Fatalf("选菜单项失败: %v", err)
	}
	settle(tt)
	if chosen != "rename" {
		t.Fatalf("交回宿主的是 %q，想要 rename", chosen)
	}
}

func TestNewMenuIconCachesPerSVG(t *testing.T) {
	// 原生要求菜单图标只转一次（要栅格化 64 像素），每帧重转就是每帧白干活。
	if got := NewMenuIcon(nil); got != nil {
		t.Fatal("没有 SVG 时应当返回 nil，好让调用处跳过 Icon()")
	}
	svg := lucide.Trash()
	first := NewMenuIcon(svg)
	if first == nil {
		t.Skip("这台机器转不出菜单图标（无平台图形上下文），缓存无从验证")
	}
	if second := NewMenuIcon(svg); !reflect.ValueOf(first).Equal(reflect.ValueOf(second)) {
		t.Fatal("同一张 SVG 转了两次，菜单每帧都在重新栅格化")
	}
}
