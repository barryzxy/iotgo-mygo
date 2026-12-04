package components

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// basic_test.go 只验一件件「点下去到底发生了什么」：回调有没有触发、绑定值
// 有没有写回、禁用与进行中有没有吃掉点击、图标按钮有没有丢掉无障碍名。
// 配色、圆角、字号一律不断言——那些改文案改调色板就会红，是给人看的。

// newTester 用停走的时钟跑一个视图：底色与拇指位移都是动画，
// 时钟跟着真实时间走的话，断言会读到插值中间态。
func newTester(t *testing.T, view func(c *ui.Context)) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, 480, 360, ui.TesterOptions{Now: time.Unix(0, 0)})
	settle(tt)
	return tt
}

// settle 推一帧、把时间放过一整秒再推一帧，让所有动效收敛到终值。
func settle(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
}

// click 把「找不到或被遮挡」当成失败：点了个寂寞的测试比不点更坏。
func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击 %q 失败: %v", label, err)
	}
	settle(tt)
}

// column 是测试视图的外壳：给组件真实的空间，别把控件挤没面积。
// draw 接 c 而不是闭包捕获，因为 ui.Context 只在当前绘制轮次有效。
func column(draw func(c *ui.Context)) func(c *ui.Context) {
	return func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(10).Children(func() { draw(c) })
	}
}

// 点击按钮要正好触发一次 OnClick：多帧重绘不该重复触发，一次点击也不该丢。
func TestButtonClickFiresOnce(t *testing.T) {
	var clicks int
	tt := newTester(t, column(func(c *ui.Context) {
		Button(c, "保存全部", ButtonProps{OnClick: func() { clicks++ }})
	}))
	click(t, tt, "保存全部")
	if clicks != 1 {
		t.Fatalf("一次点击触发了 %d 次 OnClick", clicks)
	}
}

// 禁用与进行中的按钮不能吃点击：等待串口回包时连点两下不该发两条指令。
func TestButtonDisabledAndLoadingIgnoreClicks(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    ButtonProps
	}{
		{"禁用", ButtonProps{Disabled: true}},
		{"进行中", ButtonProps{Loading: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var clicks int
			p := tc.p
			p.OnClick = func() { clicks++ }
			tt := newTester(t, column(func(c *ui.Context) {
				Button(c, "开始采集", p)
			}))
			click(t, tt, "开始采集")
			if clicks != 0 {
				t.Fatalf("%s态仍然触发了 %d 次 OnClick", tc.name, clicks)
			}
		})
	}
}

// 图标按钮必须把 label 兼作无障碍名：读屏不能只念「按钮」。
// （「不画成文字」验不了：MyGo 把 Label() 与绘制的文本一起归入
// Texts/HasText，要看不出区别只能比像素，按约定这类观感交给人看。）
func TestIconButtonKeepsAccessibleName(t *testing.T) {
	tt := newTester(t, column(func(c *ui.Context) {
		IconButton(c, lucide.Trash(), "删除选中项", ButtonProps{Variant: ButtonDanger})
	}))
	if _, ok := tt.AccessByRole(ui.RoleButton, "删除选中项"); !ok {
		t.Fatal("图标按钮丢了 button 角色或无障碍名")
	}
}

// 少了图标或少了名字就是「图标裸奔」，构造时立刻炸，不留到线上猜。
func TestIconButtonRequiresIconAndLabel(t *testing.T) {
	cases := map[string]func(c *ui.Context){
		"缺图标": func(c *ui.Context) { IconButton(c, nil, "清空显示", ButtonProps{}) },
		"缺名字": func(c *ui.Context) { IconButton(c, lucide.Eraser(), "", ButtonProps{}) },
	}
	for name, draw := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s 时 IconButton 没有 panic", name)
				}
			}()
			newTester(t, column(draw))
		})
	}
}

// 勾选框点一下要同时做两件事：写回绑定值、把切换后的值交给 OnChange。
// 回调拿到旧值是最容易悄悄溜走的错：界面看上去对了，落盘的是反的。
func TestCheckboxTogglesBindingAndReports(t *testing.T) {
	checked := false
	var reported []bool
	tt := newTester(t, column(func(c *ui.Context) {
		Checkbox(c.Key("auto-report"), &checked, "启用定时上报", ToggleProps{
			OnChange: func(on bool) { reported = append(reported, on) },
		})
	}))
	click(t, tt, "启用定时上报")
	click(t, tt, "启用定时上报")
	if checked {
		t.Fatal("点两次应当回到未勾选")
	}
	if len(reported) != 2 || !reported[0] || reported[1] {
		t.Fatalf("OnChange 报的是 %v，应为 [true false]", reported)
	}
}

// 单选项把自己的值写进 *selected，而不是只记住「我被点了」。
func TestRadioWritesSelectedValue(t *testing.T) {
	mode := "tcp"
	var fired int
	touched := func(bool) { fired++ }
	tt := newTester(t, column(func(c *ui.Context) {
		ui.RadioGroup(c, func() {
			Radio(c.Key("radio-tcp"), &mode, "tcp", "TCP 客户端", ToggleProps{OnChange: touched})
			Radio(c.Key("radio-udp"), &mode, "udp", "UDP 广播", ToggleProps{OnChange: touched})
		})
	}))
	click(t, tt, "UDP 广播")
	if mode != "udp" {
		t.Fatalf("选中另一项后 *selected 是 %q", mode)
	}
	if fired != 1 {
		t.Fatalf("一次选择触发了 %d 次 OnChange", fired)
	}
}

// 开关切换绑定值并汇报新值；轨道只是把它画出来，不自己记一份。
func TestSwitchTogglesBindingAndReports(t *testing.T) {
	on := false
	var reported []bool
	tt := newTester(t, column(func(c *ui.Context) {
		Switch(c.Key("keep-alive"), &on, "启用心跳", ToggleProps{
			OnChange: func(v bool) { reported = append(reported, v) },
		})
	}))
	click(t, tt, "启用心跳")
	click(t, tt, "启用心跳")
	if on {
		t.Fatal("点两次应当回到关闭")
	}
	if len(reported) != 2 || !reported[0] || reported[1] {
		t.Fatalf("OnChange 报的是 %v，应为 [true false]", reported)
	}
}

// 分段条点哪段就把哪个下标写回 *selected：它绑的是指针，不是回调参数。
func TestSegmentedSelectsIndex(t *testing.T) {
	selected := 0
	tt := newTester(t, column(func(c *ui.Context) {
		Segmented(c.Key("view-mode"), &selected, []string{"实时曲线", "寄存器表", "报文流"}, SegmentedProps{Fill: true, Label: "视图模式"})
	}))
	click(t, tt, "寄存器表")
	if selected != 1 {
		t.Fatalf("点中间一段后 selected 是 %d", selected)
	}
	click(t, tt, "报文流")
	if selected != 2 {
		t.Fatalf("点最后一段后 selected 是 %d", selected)
	}
}

// 输入框要把键入写进 *value，并按顺序汇报变化与回车：
// 宿主靠 OnChange 标脏、靠 OnSubmit 发起连接，漏一个就是「改了但没保存」。
func TestInputTypingWritesValueAndFires(t *testing.T) {
	value := ""
	changes, submits := 0, 0
	tt := newTester(t, column(func(c *ui.Context) {
		Input(c.Key("host"), &value, InputProps{
			Label:       "主机地址",
			Placeholder: "输入设备 IP",
			OnChange:    func() { changes++ },
			OnSubmit:    func() { submits++ },
		})
	}))
	// 用 Tab 拿焦点而不是点击：占位文字不算 label 节点，而标签文字
	// 的几何中心落在外壳里，点上去只会命中背景。
	tt.Key(0, ui.KeyTab)
	settle(tt)
	if !tt.Focused("主机地址") {
		t.Fatal("Tab 没能把焦点送进输入框，后面的键入无意义")
	}
	tt.Type("10.0.0.8")
	settle(tt)
	if value != "10.0.0.8" {
		t.Fatalf("键入落在 %q", value)
	}
	if changes == 0 {
		t.Fatal("内容变了但 OnChange 没触发")
	}
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if submits != 1 {
		t.Fatalf("按一次回车触发了 %d 次 OnSubmit", submits)
	}
}

// 密码框的显隐切换只改显示，不能改内容，也不能换了状态还写着「显示」。
func TestInputRevealToggleRelabelsWithoutTouchingValue(t *testing.T) {
	value := "s3cret"
	tt := newTester(t, column(func(c *ui.Context) {
		Input(c.Key("pwd"), &value, InputProps{Label: "登录密码", Reveal: true})
	}))
	click(t, tt, "Show password")
	if _, ok := tt.Access("Hide password"); !ok {
		t.Fatal("切换后按钮还写着 Show password，读屏会骗人")
	}
	if value != "s3cret" {
		t.Fatalf("显隐切换把内容改成了 %q", value)
	}
}
