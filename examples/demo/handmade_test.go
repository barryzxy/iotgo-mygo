package main

import (
	"math"
	"testing"

	"github.com/barryzxy/iotgo-mygo/smithchart"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// handCheck 驱动一段手写示例：把示例画进自己的窗口，用真鼠标键盘点它，然后读包级
// 状态字段。断言一律落在「宿主的状态有没有按承诺变」上，不落在我写了哪些字上——
// 措辞改了不该让测试红。
type handCheck = func(t *testing.T, tt *ui.Tester)

// handChecks 必须与 handmade 一一对应：示例写着却没人点过，签名变了也照样画得出来。
// 下面的 TestHandmadeDemos 会把缺检查的条目直接判红。
var handChecks = map[string]handCheck{
	"button.Button":      checkHandButton,
	"input.TextInput":    checkHandInput,
	"overlay.AnchorMenu": checkHandAnchorMenu,
	"layout.ScrollArea":  checkHandScrollArea,
	"form.SettingsPage":  checkHandSettings,
	"smithchart.Chart":   checkHandSmith,
	// block 那六块的检查写在 handmade_block_test.go：六段检查再挤进这张文件就顶到
	// 那根 500 行线，拆的是文件而不是拆到别的包去（示例也在另一半 handmade_block.go）。
	"block.StatusPage":     checkHandStatus,
	"block.LatencyTable":   checkHandLatency,
	"block.ReleaseGate":    checkHandGate,
	"block.DeployPipeline": checkHandPipeline,
	"block.ReviewPanel":    checkHandReview,
	"block.TeamDirectory":  checkHandTeam,
	// screen 那三页的检查写在 handmade_screen_test.go：跟 block 一样，不拿三页
	// 挤到那根 500 行线上。
	"screen.MonitorWall":    checkHandWall,
	"screen.AdminDesk":      checkHandDesk,
	"screen.SettingsWindow": checkHandWindow,
	// data 那几件的检查写在 handmade_data_test.go：示例本身在 handmade_data.go。
	"data.TreeGrid": checkHandTreeGrid,
	"data.TreeView": checkHandTreeView,
}

// resetHand 把包级示例状态收回起点：这些变量是宿主替控件养的，上一条测试留下的
// 痕迹会让下一条的断言毫无意义。
func resetHand() {
	handSaved, handWipe = 0, 0
	handName, handSent = handNameSeed, ""
	handAction, handOpen = -1, false
	// 滚动位置是控件自己存的那个信号对象：换一个新的就把偏移收回原点了。
	handScroll = ui.NewScrollState()
	handCat, handStatic, handCues = "conn", false, true
	handSmithView = smithchart.View{}
	handSmithZ, handSmithTurn = smithchart.Z{R: 1.92, X: -0.34}, 0
	handSmithFine, handSmithWave, handSmithQuality = false, false, false
	resetBlockHand()
	resetScreenHand()
	resetDataHand()
	resetTreeHand()
}

// TestHandmadeDemos 逐条跑手写示例。渲染本身不崩是最低要求（签名一改，画进 Tester
// 就红），真正要看的是每条检查点完之后的状态。
func TestHandmadeDemos(t *testing.T) {
	for key, d := range handmade {
		check, ok := handChecks[key]
		if !ok {
			t.Errorf("%s 有手写示例却没有对应的检查", key)
			continue
		}
		if !inRegistry(key) {
			t.Errorf("%s 写了手写示例，但注册表里没有这件（键拼错或该件已改名）", key)
		}
		t.Run(key, func(t *testing.T) {
			resetHand()
			draw, space := d.draw, d.space
			if space == 0 {
				space = 46
			}
			// 示例要看见点击的效果就得重画：视图只跑一次，所以这里照 app 的写法把
			// 舞台套在 DynamicOn 里，示例里那些 a.bump() 才有落点。不套的话，点完
			// 圆图那档「转半圈」按钮，盘面还是老样子，测的就不是示例了。
			a := newApp()
			// 舞台与 app 里的 handStage 同一个形状：示例里的 Grow(1) 需要一个有界的框，
			// 否则滚动区会被内容撑到刚好装下，MaxY 永远是 0，测的就不是滚动了。
			tt := ui.NewTester(func() {
				ui.DynamicOn(a.rev.Get, func(int) {
					c := ui.Current()
					t := c.Theme()
					ui.Column().Style(s.Width(s.Fill), s.Height(t.Space(space)), s.Padding(t.Space(1))).
						Children(func() { draw(a) })
				})
			}, 760, 560)
			tt.Frame()
			check(t, tt)
		})
	}
}

// inRegistry 看这个键对不对得上 demogen 生成的注册表条目。手写示例表是手写的，
// 组件改名之后它会安静地失效——舞台再也换不上，谁也不会发现。泛型件走的是 generics
// 那一张（反射拿不到它们的函数值，进不了 comps），所以两张都得认，
// 否则给 data.TreeGrid 写的好示例会被当成拼错的键判红。
func inRegistry(key string) bool {
	for _, list := range [][]comp{comps, generics} {
		for _, w := range list {
			if w.pkg+"."+w.name == key {
				return true
			}
		}
	}
	return false
}

// TestHandedDemosGetCards 断每条手写示例在页面上真有一张卡片：舞台是照着 a.items 换的，
// 键拼错、组件改名、或 comps 那一条变得不可调用，示例就只是包里的死代码——画得出来却
// 再也没人看得到。泛型件不在 comps 里，靠 app.go 那段循环从 generics 补卡片，断的正是这一条。
func TestHandedDemosGetCards(t *testing.T) {
	a := newApp()
	have := map[string]bool{}
	for _, w := range a.items {
		have[w.pkg+"."+w.name] = true
	}
	for key := range handmade {
		if !have[key] {
			t.Errorf("%s 写了手写示例，页面上却没有这张卡片", key)
		}
	}
}

// checkHandButton 点两次「保存」再点「删除」：计数走的是 Clicked()，只涨一次说明
// 事件被吞过，删掉计数那行则两项都该红。
func checkHandButton(t *testing.T, tt *ui.Tester) {
	for i := 0; i < 2; i++ {
		if err := tt.Click("保存"); err != nil {
			t.Fatalf("点不到保存按钮: %v", err)
		}
		tt.Frame()
	}
	if handSaved != 2 || handWipe != 0 {
		t.Errorf("点两次保存之后 saved=%d wipe=%d，想要 2 与 0", handSaved, handWipe)
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("点不到删除按钮: %v", err)
	}
	tt.Frame()
	if handWipe != 1 {
		t.Errorf("高危档没把点击送到宿主: wipe=%d", handWipe)
	}
}

// checkHandInput 先打字再回车：Typed 之后绑定的值就该跟着变（控件吃指针的承诺），
// 而 handSent 必须等到回车才动——把 Submitted 写成 Changed 这里就会红。
func checkHandInput(t *testing.T, tt *ui.Tester) {
	r, ok := tt.Find("设备名")
	if !ok {
		t.Fatal("输入框没有可读名：LeadingIcon 只是装饰，名字得自己链 Label")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Type("-02")
	tt.Frame()
	if handName != handNameSeed+"-02" {
		t.Fatalf("打字没进到绑定值里，现在是 %q", handName)
	}
	if handSent != "" {
		t.Errorf("还没回车就记下了提交值 %q", handSent)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if handSent != handName {
		t.Errorf("回车之后提交值是 %q，绑定值是 %q", handSent, handName)
	}
}

// checkHandAnchorMenu 走完浮层的整条承诺：trigger 展开、选中写回 chosen 并收起、
// Disabled 项占位但不吃点击。
func checkHandAnchorMenu(t *testing.T, tt *ui.Tester) {
	if err := tt.Click("设备操作"); err != nil {
		t.Fatalf("点不到 trigger: %v", err)
	}
	tt.Frame()
	if !handOpen {
		t.Fatal("点了 trigger 菜单没展开，open 指针没接上")
	}
	if err := tt.Click("重启设备"); err != nil {
		t.Fatalf("展开之后点不到菜单项: %v", err)
	}
	tt.Frame()
	if handAction != 1 || handOpen {
		t.Errorf("选完是 action=%d open=%v，想要 1 与 false", handAction, handOpen)
	}
	if err := tt.Click("设备操作"); err != nil {
		t.Fatalf("收起之后点不开 trigger: %v", err)
	}
	tt.Frame()
	if err := tt.Click("移除设备"); err != nil {
		t.Fatalf("禁用项该还在原位: %v", err)
	}
	tt.Frame()
	if handAction != 1 {
		t.Errorf("禁用项被选中了，action=%d", handAction)
	}
}

// checkHandScrollArea 确认滚动区真的在滚：内容比可视区高（MaxY 由容器写），宿主写
// 进 State 的偏移会被采纳，滚轮再动它。把 State 换成 ui.Local，第一条就会红。
func checkHandScrollArea(t *testing.T, tt *ui.Tester) {
	tt.Frame()
	if handScroll.MaxY() <= 0 {
		t.Fatalf("内容没有溢出可视区（MaxY=%v），这段示例根本没在滚", handScroll.MaxY())
	}
	handScroll.ScrollTo(0, 40)
	tt.Frame()
	if handScroll.Y() <= 0 {
		t.Errorf("宿主写的偏移被丢掉了，Y=%v", handScroll.Y())
	}
	before := handScroll.Y()
	tt.Scroll(ui.Point{X: 200, Y: 60}, 0, 120)
	tt.Frame()
	if handScroll.Y() == before {
		t.Errorf("滚轮滚了 120 而偏移没动，还是 %v", handScroll.Y())
	}
}

// checkHandSettings 只点分类栏：两侧都是宿主的字段——开局得照 handCat 现有的选中
// 走，点完得把新分类写回来。开关那一路（SettingsItem.Toggle → choice.SwitchOnly）的
// 点击行为在 choice/form 包里有测试，这里再去按像素位置只是把布局钉死。
func checkHandSettings(t *testing.T, tt *ui.Tester) {
	tt.Frame()
	if handCat != "conn" {
		t.Fatalf("开局分类是 %q，页面把宿主的选中改写了", handCat)
	}
	if err := tt.Click("交互"); err != nil {
		t.Fatalf("点不到分类: %v", err)
	}
	tt.Frame()
	if handCat != "ux" {
		t.Fatalf("点分类之后 handCat=%q，页面没往宿主写回选中项", handCat)
	}
	if err := tt.Click("连接"); err != nil {
		t.Fatalf("点不回第一个分类: %v", err)
	}
	tt.Frame()
	if handCat != "conn" {
		t.Errorf("来回切分类之后停在 %q，想要 conn", handCat)
	}
}

// checkHandSmith 走完圆图交给宿主的三个量：点盘面立下读数（View.Shown/Picked）、
// OnPick 把阻抗送回宿主、切「导纳读法」只转画法。最后那步是真判据：转半圈后在圆心
// 对称的那一点上，读回来的必须还是同一个阻抗——漏改 out 或 gammaAt 中的任意一处，
// 指针就会拾到图上根本没有的位置。
//
// 另外三个开关（细致网格、Q 值圆、驻波）只往 Grid/Labels 里写值，没有别的宿主状态
// 可断，所以这里只确认它们吃得到点击、且画面仍画得出来：把值写错到 Props 里是
// smithchart 包自己的测试负责的，不是这段示例。
func checkHandSmith(t *testing.T, tt *ui.Tester) {
	r, ok := tt.Find("Smith Chart")
	if !ok {
		t.Fatal("圆图没有可读名：Label 没落到元素上，读屏用户找不到它")
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	tt.MoveTo(ui.Point{X: cx + 16, Y: cy - 16})
	tt.Frame()
	tt.ClickAt(ui.Point{X: cx + 16, Y: cy - 16})
	tt.Frame()
	if !handSmithView.Shown {
		t.Fatal("点了盘面却没立下读数，View 的指针没接上或盘子太小")
	}
	if handSmithView.Picked.R == 0 && handSmithView.Picked.X == 0 {
		t.Errorf("盘面上点了一下却读回 %+v，OnPick 没送到宿主", handSmithView.Picked)
	}
	if !(handSmithZ.R > 0) || math.IsNaN(handSmithZ.X) || math.IsInf(handSmithZ.X, 0) {
		t.Errorf("点在内盘却读回 %+v，不像是个量得出的阻抗", handSmithZ)
	}
	first := handSmithZ
	if err := tt.Click("导纳读法"); err != nil {
		t.Fatalf("点不到导纳读法: %v", err)
	}
	tt.Frame()
	if handSmithTurn != 180 {
		t.Fatalf("切完导纳读法 handSmithTurn=%v，想要 180", handSmithTurn)
	}
	tt.ClickAt(ui.Point{X: cx - 16, Y: cy + 16})
	tt.Frame()
	if got := handSmithView.Picked; math.Abs(got.R-first.R) > 1e-6 || math.Abs(got.X-first.X) > 1e-6 {
		t.Errorf("转半圈后对称点读回 %+v，想要 %+v", got, first)
	}
	// 三层读数各开一次再关掉：按钮吃不到点击或图在某个档位画不出来，都会在这里红。
	for _, name := range []string{"细致网格", "Q 值圆", "驻波"} {
		if err := tt.Click(name); err != nil {
			t.Fatalf("点不到%s: %v", name, err)
		}
		tt.Frame()
		switch name {
		case "细致网格":
			if !handSmithFine {
				t.Errorf("按了细致网格而 handSmithFine 没翻")
			}
		case "Q 值圆":
			if !handSmithQuality {
				t.Errorf("按了 Q 值圆而 handSmithQuality 没翻")
			}
		case "驻波":
			if !handSmithWave {
				t.Errorf("按了驻波而 handSmithWave 没翻")
			}
		}
		if err := tt.Click(name); err != nil {
			t.Fatalf("关不掉%s: %v", name, err)
		}
		tt.Frame()
	}
	if handSmithFine || handSmithQuality || handSmithWave {
		t.Errorf("再按一次没关掉：fine=%v quality=%v wave=%v", handSmithFine, handSmithQuality, handSmithWave)
	}
}
