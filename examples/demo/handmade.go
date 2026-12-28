package main

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/form"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/smithchart"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// handDemo 是一段手写的示例。自动造参只保证「画得出来」，保证不了「画得像用法」：
// 反射填进去的字符串没有语义，指针参数每次重建都换地址，浮层永远停在关着的样子。
// 表里的键与 stage 用的 `包名.组件名` 同一个形状，命中就换掉反射舞台。
//
// 这几件是 app 侧 ui_kit.go 的底座，它们的用法承诺写错会散到八个宿主仓，所以每段
// 示例都配一条会点真鼠标的测试（见 handmade_test.go），而不是只列个名字。
type handDemo struct {
	// space 是舞台高度，按主题空间单位算（t.Space 要 float32）；0 表示沿用自动舞台那一档。
	space float32
	// draw 在舞台里画出这段示例，画进当前父节点即可，返回值没有宿主会接。
	//
	// 参数是示例浏览器自己：视图只跑一次，示例里「点完之后该换个样子」的那几处
	// 得靠 a.bump() 把整片卡片重画一遍，所以宿主必须递进去。
	draw func(a *App)
}

// handmade 是手写示例表。新增一条就必须在 handmade_test.go 配一条同键的检查，
// 那里的测试会把「有条目没检查」直接判红——示例写着却没人点过，和没写一样。
var handmade = map[string]handDemo{
	"button.Button":      {space: 12, draw: handButton},
	"input.TextInput":    {space: 14, draw: handInput},
	"overlay.AnchorMenu": {space: 14, draw: handAnchorMenu},
	"layout.ScrollArea":  {space: 34, draw: handScrollArea},
	"form.SettingsPage":  {space: 96, draw: handSettings},
	"smithchart.Chart":   {space: 88, draw: handSmith},
	// block 那六块：一屏成品的高度不一样，舞台按内容给。
	"block.StatusPage":     {space: 78, draw: handStatus},
	"block.LatencyTable":   {space: 60, draw: handLatency},
	"block.ReleaseGate":    {space: 30, draw: handGate},
	"block.DeployPipeline": {space: 34, draw: handPipeline},
	"block.ReviewPanel":    {space: 96, draw: handReview},
	"block.TeamDirectory":  {space: 52, draw: handTeam},
	// screen 那三页：整页比块高得多，舞台按内容给，不然分页与侧栏就出了窗口。
	"screen.MonitorWall":    {space: 66, draw: handWall},
	"screen.AdminDesk":      {space: 92, draw: handDesk},
	"screen.SettingsWindow": {space: 84, draw: handWindow},
	// data.TreeGrid 带类型参数，反射造不出一个实例化好的调用，所以它住在 registry 的
	// generics 而不是 comps 里——卡片只有在这里写了示例才存在（见 app.go 那段循环）。
	// 舞台给到一百档空间：七行表体加表头、页脚与换根那颗按钮，矮了行区就得靠滚动才够。
	"data.TreeGrid": {space: 100, draw: handTreeGrid},
	// data.TreeView 同为泛型件。九行树按三十二 DIP 一行，加开关那颗与一点上下留白，
	// 矮了引导线就要靠滚动才看得出连不连得上。
	"data.TreeView": {space: 90, draw: handTreeView},
}

// handNameSeed 是示例的开局值：测试打完字要拿它拼出期望，所以它得能在一处改掉。
const handNameSeed = "gateway-01"

// 跨帧状态放包级变量：控件吃指针，值必须活得比一次构建长。测试点完直接读这些
// 字段，不去断言屏幕上出现了哪些字——措辞一改测试就跟着改，那是在抄视图代码。
var (
	handSaved  int                   // button.Button 上「保存」被按下的次数
	handWipe   int                   // 「删除」被按下的次数，用来确认高危档位照收点击
	handName   = handNameSeed        // input.TextInput 绑的就是这个值
	handSent   string                // 按下回车那一刻抄下的值
	handAction = -1                  // overlay.AnchorMenu 的选中下标，-1 是还没选
	handOpen   bool                  // overlay.AnchorMenu 是否展开
	handScroll = ui.NewScrollState() // layout.ScrollArea 的滚动状态，宿主自持才能跨帧记住
	handCat    = "conn"              // form.SettingsPage 当前分类
	handStatic bool                  // 两个 Toggle 直接绑宿主字段，页上不另存副本
	handCues   = true
)

// handButton 演示 Button 的一个引擎 + Options.Variant：档位是选项里的枚举，不是
// 五个函数。图标一律与文字同义（save 对「保存」、trash 对「删除」），高危档用
// Destructive 而不是靠颜色暗示。
//
// 两次点击各自把计数推给宿主再 a.bump()：计数那行文字是构建时读的常量，不重画
// 就一直停在开局那一眼。
func handButton(a *App) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
		button.Button("保存", button.ButtonOptions{Variant: button.ButtonSolid, Icon: "save"}).OnClick(func() {
			handSaved++
			a.bump()
		})
		button.Button("删除", button.ButtonOptions{Variant: button.ButtonDestructive, Icon: "trash"}).OnClick(func() {
			handWipe++
			a.bump()
		})
		// Dense 是工具条那一档：行密的时候按钮脸要矮，不靠宿主自己改 padding。
		button.Button("取消", button.ButtonOptions{Variant: button.ButtonOutline, Dense: true})
	})
	// 字号跟着主题走，档位一变换 rev 重画整片卡片，这里不必挂绑定。
	ui.Textf("已保存 %d 次，删除 %d 次", handSaved, handWipe).
		Style(style.FontSize(t.Rem(0.85)), style.TextColor(style.Palette.TextMuted))
}

// handInput 演示 TextInput 的两条承诺：值以指针绑定、变更与提交在下一轮汇报；
// 以及 LeadingIcon 只是装饰，可读名必须自己链上去（见该字段的注释）。
func handInput(a *App) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
		// OnSubmit 在输入框自己身上：先挂回调，再链 Label 拿可读名（Label 之后
		// 返回的是通用 Element，那上面已经没有 OnSubmit 了）。
		field := input.TextInput(&handName, input.TextInputOptions{
			Placeholder: "gateway-01", LeadingIcon: "id-card",
		}).OnSubmit(func() {
			handSent = handName
			a.bump()
		})
		field.Label("设备名")
		typography.Caption("回车提交，最后一次提交的是 " + fmt.Sprintf("%q", handSent)).Style(style.TextColor(style.Palette.TextMuted))
	})
}

// handAnchorMenu 演示浮层要宿主自备的两样：一个 trigger（库不替你造按钮）和
// open/chosen 两个指针（收起与选中态都存在宿主这边）。菜单项的图标同样带文字。
func handAnchorMenu(a *App) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	menu := []overlay.MenuItem{
		{Label: "导出配置", Icon: "download"},
		{Label: "重启设备", Icon: "rotate-ccw", Keys: "Ctrl+R"},
		{Label: "恢复出厂", Icon: "trash", Group: "危险"},
		{Label: "移除设备", Icon: "eraser", Disabled: true},
	}
	trigger := button.Button("设备操作", button.ButtonOptions{Variant: button.ButtonQuiet, Dense: true})
	overlay.AnchorMenu(trigger, "设备操作", menu, &handAction, &handOpen)
	picked := "还没选过"
	if handAction >= 0 && handAction < len(menu) {
		picked = menu[handAction].Label
	}
	// 字号是主题算出的常量：档位一变整片卡片重画，这里不必挂绑定。
	ui.Text(picked).Style(style.FontSize(t.Rem(0.85)), style.TextColor(style.Palette.TextMuted))
}

// handScrollArea 演示把滚动位置交给宿主：State 传自己的 ScrollState，切换页签或
// 重进路由时偏移不会丢，测试也能直接读写它来确认滚动真的生效。
func handScrollArea(a *App) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
		layout.ScrollArea(layout.ScrollAreaOptions{State: handScroll, Gap: t.Space(1)}, func() {
			for i := 0; i < 24; i++ {
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					typography.Caption(fmt.Sprintf("第 %02d 行", i+1)).Style(style.TextColor(style.Palette.TextMuted))
					ui.Text("寄存器 0x"+fmt.Sprintf("%04X", i*8)).Style(style.Grow(1), style.SingleLine(true))
				})
			}
		}).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
	})
}

// handCats 是给 SettingsPage 的两个分类：一个用 Toggle 绑裸布尔，一个用 Build 画
// 宽控件并标 Stacked（路径框这种横向控件挤在一行文字右边会被窗口边缘切掉）。
var handCats = []form.SettingsCategory{
	{
		ID: "conn", Title: "连接", Icon: "network",
		Sections: []form.SettingsSection{{
			ID: "conn-main", Title: "链路",
			Items: []form.SettingsItem{
				{ID: "static", Title: "静态地址", Description: "关掉 DHCP，手动填主机与端口。", Toggle: &handStatic},
				{
					ID: "host", Title: "主机地址", Description: "设备的 IP 或域名。", Stacked: true,
					Build: func() {
						input.TextInput(&handName, input.TextInputOptions{
							Placeholder: "192.168.1.20", LeadingIcon: "globe",
						}).Label("主机地址")
					},
				},
			},
		}},
	},
	{
		ID: "ux", Title: "交互", Icon: "sliders-horizontal",
		Sections: []form.SettingsSection{{
			ID: "ux-main", Title: "反馈",
			Items: []form.SettingsItem{
				{ID: "cues", Title: "组件音效", Description: "点击与删除时给一声。", Toggle: &handCues},
			},
		}},
	},
}

// handSettings 演示 SettingsPage 的分类栏 + 右侧内容区：分类选中态是宿主持有的
// *string，页面自己不管状态。整页需要的高度远超卡片，舞台给它单独放宽。
//
// 1.0 里它返回两个元素——整行与右侧内容区：前者拿到手就已经画进舞台，后者是给
// 「要在右区顶上再加一条工具条」的宿主留的接口，示例不需要，丢掉即可。
func handSettings(a *App) {
	form.SettingsPage(&handCat, handCats, form.SettingsPageOptions{
		Title: "设备设置", SearchLabel: "搜索设置项", SearchPlaceholder: "音效",
	})
}

// handSmithZ 是最后一次在盘面上取到的阻抗：OnPick 送来的值得宿主自己养着，
// 库只在 View 里记读数与盘面。「导纳读法」那档只转画法，所以它单独存一个量。
var (
	handSmithView    smithchart.View
	handSmithZ       = smithchart.Z{R: 1.92, X: -0.34}
	handSmithTurn    float64
	handSmithFine    bool // 细致网格：把印刷图那整条梯子摆出来，档位是 Grid.Density
	handSmithWave    bool // 驻波：沿实轴铺电压包络，开关在 Labels.StandingWave
	handSmithQuality bool // Q 值圆：一族过短路点与开路点的弧，开关在 Labels.Quality
	handSmithThin    bool // 两端降密：轴两头挤成墨墙的圆与弧不再画，开关在 Grid.Thin
	handSmithScheme  int  // 配色方案：0 跟主题，1..4 是库里四套印刷墨色，点一下换下一套
)

// handSmithSchemeNames 是按钮上那几个字，顺序照 Schemes 给的那四套，头一档是
// 「没说方案」。示例不调 T()，所以这里直接写中文。
var handSmithSchemeNames = []string{"跟随主题", "仪器标准", "均衡清爽", "学术低调", "极简单色"}

// handSmithSchemeName 是当前那档的名字，越界收到「跟随主题」：存下来的序号活得比
// 写它的那一轮久，示例也不能因为一个陌生的数就画不出来。
func handSmithSchemeName() string {
	if handSmithScheme < 0 || handSmithScheme >= len(handSmithSchemeNames) {
		return handSmithSchemeNames[0]
	}
	return handSmithSchemeNames[handSmithScheme]
}

// handSmith 演示圆图交给宿主的两个跨帧量：View 记读数与盘面尺寸，OnPick 在松手
// 或回车那一刻把阻抗送回来。三列外圈刻度与分档细网格都开着，就是印刷图那张的
// 样子；因为三列刻度各要一条半径上的位置，盘子太扁就只剩下半张，所以这段舞台
// 比别的几段高一档。库内不调 T()，Label 直接给英文字面量，宿主有 i18n 时在这里
// 换成自己的翻译。转半圈是导纳图的读法：盘面、刻度、读数一个都没变，只是图倒
// 过来拿。其余几个开关是同一张图能加的几层读数：网格换档、Q 值圆、驻波包络，
// 它们都只是往 Labels 与 Grid 里写值，页面不需要为它们另画任何东西。其中两档是
// 同一件事的两侧：Grid.Thin 管轴两头那圈挤成墨墙的线，Scheme 管一张印刷图的五
// 个角色该用什么墨色——方案只说它接管的那几色，盘面、刻度与数字仍跟主题，所以
// 「换一套配色」不必抄一份主题的颜色，也不必怕深色窗口上看不见深墨。
func handSmith(a *App) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			handToggle(a, "导纳读法", handSmithTurn != 0, func() {
				if handSmithTurn == 0 {
					handSmithTurn = 180
				} else {
					handSmithTurn = 0
				}
			})
			handToggle(a, "细致网格", handSmithFine, func() { handSmithFine = !handSmithFine })
			handToggle(a, "两端降密", handSmithThin, func() { handSmithThin = !handSmithThin })
			handToggle(a, "配色："+handSmithSchemeName(), handSmithScheme != 0, func() {
				handSmithScheme = (handSmithScheme + 1) % len(handSmithSchemeNames)
			})
			handToggle(a, "Q 值圆", handSmithQuality, func() { handSmithQuality = !handSmithQuality })
			handToggle(a, "驻波", handSmithWave, func() { handSmithWave = !handSmithWave })
			typography.Caption("读数 " + smithchart.FormatZ(handSmithZ)).Style(style.TextColor(style.Palette.TextMuted))
		})
		// AllLabels 是印刷图那一套，Q 值圆与驻波不在里面：它们是在盘上算出来的
		// 读数，不是盘面自带的数字，所以只由这三个开关说了算。
		labels := smithchart.AllLabels()
		labels.Quality = handSmithQuality
		labels.StandingWave = handSmithWave
		grid := smithchart.Grid{Thin: handSmithThin}
		if handSmithFine {
			grid.Density = smithchart.DensityFine
		}
		// 四套方案是四套墨色而不是四种画法：Scheme.Palette 把扫频、导纳网、驻波圆、
		// 等 Q 圆与标记点一次说定，导纳网顺带细一档，剩下的仍交给主题。第二张网要
		// 看得见才谈得上配色，所以选了方案就顺手把它铺上。
		var pal *smithchart.Palette
		if s := smithchart.Scheme(handSmithScheme); s != 0 {
			grid.Admittance = true
			given := s.Palette(t)
			pal = &given
		}
		smithchart.Chart(smithchart.Props{
			Labels:  labels,
			Grid:    grid,
			View:    &handSmithView,
			Rotate:  handSmithTurn,
			Label:   "Smith Chart",
			Palette: pal,
			Points:  []smithchart.Point{{Z: handSmithZ, Name: "Input", VSWR: true}},
			OnPick: func(z smithchart.Z) {
				handSmithZ = z
				// 读数那行字与盘面都是构建时给的量：推一次宿主，让卡片带着新读数重画。
				a.bump()
			},
		}).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
	})
}

// handToggle 是圆图工具条上的一个开关档：亮的那档用 Solid，其余用 Quiet，
// 于是「按下去了没有」是看得见的。几档都长同一个形状，就不必各写一遍。
//
// flip 只改包级字段，重画由宿主接：亮态是构建时按 on 算出来的 variant。
func handToggle(a *App, label string, on bool, flip func()) {
	variant := button.ButtonQuiet
	if on {
		variant = button.ButtonSolid
	}
	button.Button(label, button.ButtonOptions{Variant: variant, Dense: true}).OnClick(func() {
		flip()
		a.bump()
	})
}
