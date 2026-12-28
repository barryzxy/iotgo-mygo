package main

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/dashboard"
	"github.com/barryzxy/iotgo-mygo/data"
	"github.com/barryzxy/iotgo-mygo/form"
	"github.com/barryzxy/iotgo-mygo/screen"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这三段是 screen 那三页的手写示例。页比块更吃状态：入口、页码、筛选、脏标志全在
// 宿主手里，反射卡片拿零值拼一次只会撞上「缺少指针」那句校验。所以 seed 放这里，
// 检查点完读的还是下面那些字段。

// deskNames 是台账那七台设备：AdminDesk 一页两行，示例按宿主页码去取那一批——
// 真宿主是从库里分页取的，这里只是把同一件事演出来。
var deskNames = []string{"gateway-01", "gateway-02", "ingest-07", "console-03", "relay-11", "probe-05", "edge-09"}

// screenHand 是三页共用的宿主状态。页一律「指针进、回调出」，这里放的全是宿主自己
// 养的量，所以点脏之后能整份收回开局。
type screenHand struct {
	// MonitorWall：顶栏那颗实时数，与那一格要不要跨整排。
	live int
	wide bool
	// AdminDesk：入口下标、页码（从 1 数）、选中行、排序、搜索词与已选筛选。
	section int
	page    int
	chosen  int
	sort    ui.SortOrder
	search  string
	filters []form.Filter
	// SettingsWindow：脏标志，与两只手各被叫了几次。
	dirty  bool
	saved  int
	undone int
}

// screenSeed 拼一份开局状态：页码从 1 起（navigation.Pagination 就认这个），选中行
// -1 表示还没点过任何一行。
func screenSeed() screenHand {
	return screenHand{live: 1280, page: 1, chosen: -1}
}

// handScreen 声明即拼好，而不是等谁先叫一遍 resetScreenHand：示例页那一整轮遍历
// （walkedApp）不会先重置，冷着画三页当场就 panic，而手写舞台一 panic 就约下一轮
// 重画，整页从此在「崩一次、重画一次」里出不来。
var handScreen = screenSeed()

// resetScreenHand 把那份宿主状态收回开局：上一条检查已经把它点脏（翻过页、存过
// 设置），下一条不能拿点脏的那份当开局。
func resetScreenHand() { handScreen = screenSeed() }

// handWall 演示大屏那面墙：格子里塞的全是 dashboard 的成品件，跨整排那一格装的是
// 一句说明。顶栏那颗计数读宿主的 live——示例推一下，屏上的数就跟着换。
func handWall(a *App) {
	// 两只按钮摆在整页前面：一墙格子比舞台高，摆到最后就出了窗口，谁也没法按它。
	handToggle(a, "推一波请求", false, func() {
		handScreen.live += 340
		a.bump()
	})
	handToggle(a, "加一排宽格", handScreen.wide, func() {
		handScreen.wide = !handScreen.wide
	})
	screen.MonitorWall(screen.MonitorWallOptions{
		Title: "车间大屏", Brand: "产线 A", Live: &handScreen.live,
		Alive: "每分钟请求", Note: "近 60 秒", Columns: 3, Cell: 30, Body: 190,
		Panels: wallPanels(),
	})
}

// wallPanels 是三页示例的格子料：两格窄的、按需再来一格跨整排的。宿主自己决定
// 每格画什么，页只给它一块定高的地方。
func wallPanels() []screen.WallPanel {
	out := []screen.WallPanel{
		{Title: "吞吐", Draw: func() {
			dashboard.MetricTile("每分钟", fmt.Sprintf("%d", handScreen.live), "+4.2%",
				[]float64{980, 1120, 1040, 1260, float64(handScreen.live)}, dashboard.MetricTileOptions{Icon: "activity"})
		}},
		{Title: "主机负载", Draw: func() {
			dashboard.ServerLoad(0.62, 0.44, dashboard.ServerLoadOptions{Host: "edge-09", CPU: "CPU", Memory: "内存"})
		}},
		{Title: "链路", Draw: func() {
			// 跨整排那一格由宿主的旗子决定：宽窄同一次改动，虚拟化只重建视口里那一排。
			if !handScreen.wide {
				dashboard.HealthRing(88, dashboard.HealthRingOptions{Label: "整体健康", Good: "好", Fair: "一般", Poor: "差"})
				return
			}
			dashboard.StatusGrid([]dashboard.Service{
				{Name: "采集", Detail: "2.1k/s", Status: dashboard.Up},
				{Name: "转发", Detail: "eu-west", Status: dashboard.Degraded},
				{Name: "告警", Detail: "证书过期", Status: dashboard.Down},
			}, dashboard.StatusGridOptions{Title: "服务", States: [3]string{"正常", "降级", "故障"}})
		}},
	}
	if handScreen.wide {
		out[2].Cols = 2
	}
	return out
}

// handDesk 演示整台管理台：侧栏、筛选、表与分页共用同一批宿主指针。表的两行按宿主
// 页码去取——翻页不是把同一批数字再画一遍。
func handDesk(a *App) {
	handToggle(a, "翻到最后一页", handScreen.page == 4, func() {
		handScreen.page = 4
		a.bump()
	})
	screen.AdminDesk(screen.AdminDeskOptions{
		Title: "设备台账", Summary: fmt.Sprintf("%d 台在册", len(deskNames)),
		Nav: "入口", Section: &handScreen.section,
		Sections: []screen.DeskSection{
			{Key: "dev", Label: "设备", Icon: "hard-drive"},
			{Key: "ops", Label: "值班", Icon: "users"},
			{Key: "net", Label: "链路", Icon: "plug"},
		},
		Search: &handScreen.search, SearchHint: "找设备",
		Filters: &handScreen.filters, Clear: "清掉筛选",
		Facets: []form.Facet{{Title: "状态", Options: []string{"在线", "离线"}, Counts: []int{5, 2}}},
		Table:  "设备", Rows: 2, Chosen: &handScreen.chosen, Sort: &handScreen.sort,
		Columns: []data.Column{
			{Title: "名称", Width: 160, ID: "name"},
			{Title: "状态", Width: 96, ID: "state"},
			{Title: "区域", Width: 96, ID: "region"},
		},
		Cell: func(row, col int) {
			switch col {
			case 0:
				ui.Text(deskRow(row)).Style(style.SingleLine(true))
			case 1:
				// 只给一列挂徽章：另一列是纯文字，读者才分得出哪一列在说状态。
				typography.Caption(deskState(row)).Style(style.TextColor(style.Palette.TextMuted))
			default:
				ui.Text([]string{"eu-west", "us-east", "ap-south"}[row%3]).Style(style.SingleLine(true))
			}
		},
		Empty: "这一页没有设备", Page: &handScreen.page, Pages: 4,
		PageWord: "第 %d 页", Footer: "两行一页",
	})
}

// deskRow 取那一行的设备名：页码从 1 数，所以偏移先减一。第七台之后没有料了，
// 就绕回开头——示例不因为最后半页就画不出来。
func deskRow(row int) string {
	return deskNames[((handScreen.page-1)*2+row)%len(deskNames)]
}

// deskState 给那一行一句状态：奇数那几台离线，好让「在线」那条筛选点下去之后，
// 屏上两行确实换了。
func deskState(row int) string {
	if (handScreen.page+row)%2 == 0 {
		return "离线"
	}
	return "在线"
}

// handWindow 演示设置窗那一横：页自己不写数据，落盘与还原都回到宿主手里，
// 宿主改完脏标志再重画，那一横就自己收回去。
func handWindow(a *App) {
	handToggle(a, "改一条设置", handScreen.dirty, func() {
		handScreen.dirty = !handScreen.dirty
	})
	screen.SettingsWindow(&handCat, handCats, func() bool { return handScreen.dirty }, screen.SettingsWindowOptions{
		Title: "网关设置", Message: "有没保存的改动", Discard: "放弃", Save: "保存",
		Hint:  "改动只作用于这台网关",
		Apply: func() { handScreen.saved++; handScreen.dirty = false; a.bump() },
		// 没递 Revert 时那一颗由页自己按住——这里递了，示例把它按下去的次数记下来。
		Revert:  func() { handScreen.undone++; handScreen.dirty = false; a.bump() },
		Actions: func() { typography.Caption("导出配置").Style(style.TextColor(style.Palette.TextMuted)) },
	})
}
