package tmaitools

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// word 填一句缺了的说法。
//
// 库没有自己的翻译器（见 PageWords 上那段同样的交代），所以面板上的每一句话都是
// 宿主的参数：留空退英文默认，与 code 包里那些工具件同一条口径。
func word(p *string, d string) {
	if *p == "" {
		*p = d
	}
}

// face 是一行「小标题在上、控件在下」的字段。
//
// 工具箱的面板比设置页密得多——进制一件就要摆下输入框、基数选择与四行读数。
// 所以标题不占一整档字号：Rem(0.72) 与左栏分节名同档，一屏能立起六个字段而不必滚动。
// 控件交给调用方画，因为字段可能是输入框、分段按钮，也可能是三十颗方格。
func face(caption string, build func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
		ui.Text(caption).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
			s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.TextMuted))
		build()
	})
}

// readout 是一行读数：定宽的标签、等宽的值、末尾一颗复制钮。
//
// get 是读数而不是字符串：值随输入框改，抄成字面量就冻在装配那一轮，用户读到的是
// 上一个数。CopyButton 收同一个绑定，复制出去的正是屏上这一份——所以这里绝不再
// 挂 OnClick，那颗钮的点击本身就是写剪贴板。
//
// 标签定宽 Space(11) 而不是让每行自量：一个面板常堆四五行并列，宽度不齐时值的左缘
// 会跳，而跳动的十六进制读不出十六进制。copyLabel 是宿主那句「复制」，也当无障碍名。
func readout(caption string, get func() string, copyLabel string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
		ui.Text(caption).Style(s.Width(t.Space(11)), s.Shrink(0), s.SingleLine(true), s.Ellipsis("…"),
			s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		ui.Text(get).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"),
			s.Font("monospace"), s.TextColor(s.Palette.Text))
		button.CopyButton(copyLabel, get).Style(s.Shrink(0)).Label(caption + " " + copyLabel)
	})
}

// wideReadout 是一行能折几行的读数：定宽的标签、等宽可折行的值、末尾一颗复制钮。
//
// 与 readout 的分别只在值的换行。算出来的那串字若是一整句——大写金额、转好的一段文——
// 单行加省略号就把它截在读不到的地方，抄的人只能看见「壹佰贰拾叁元肆…」；而进制、CRC
// 那些读数本来就是几个字符，折行只会白占高度。所以两种各留一件，由调用方按要抄的是
// 一个数还是一句话来挑。
//
// 值最多三行（MaxLines），再多就顶到面板边界了：真要抄的长文靠末尾那颗钮，
// 它复制的是 get 给的完整一份，与屏上截没截无关。整行改成顶端对齐而不是居中：
// 值一旦折起来，居中的标签与钮会各自漂到中间去，三行读数就对不上标签。
func wideReadout(caption string, get func() string, copyLabel string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Start)).Children(func() {
		ui.Text(caption).Style(s.Width(t.Space(11)), s.Shrink(0), s.SingleLine(true), s.Ellipsis("…"),
			s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		ui.Text(get).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(3), s.Ellipsis("…"),
			s.Font("monospace"), s.TextColor(s.Palette.Text))
		button.CopyButton(copyLabel, get).Style(s.Shrink(0)).Label(caption + " " + copyLabel)
	})
}

// badNote 是那一行「这么写解不出来」。
//
// 只在有错时出现，且带 .Key("bad")：它随输入进出，没有身份就会让下面那行读数认错
// 自己。用 Danger 字色而不是红色块——计算件的错误是一句说明，不是一个待办的动作。
// 图标不单独承担语义，旁边那句文案才是它的名字（图标规范 B 档）。
func badNote(msg *ui.Signal[string]) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Show(func() bool { return msg.Get() != "" }, func() {
		ui.Row().Key("bad").Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Style(kit.Enter).Children(func() {
			ui.Icon(icon.Must("circle-x")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx),
				s.Shrink(0), s.TextColor(s.Palette.Danger))
			ui.Text(msg.Get).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Danger))
		})
	})
}

// cell 是一格方形的小方格：glyph 写着它现在是什么，on 说它亮不亮——两者都是读数。
//
// 一格里那一个字（"1"、"A3"）必须再配一条无障碍名：屏幕阅读器念不出一个孤零零的 1，
// 图标规范 A 档要的就是这条（那句话可以只挂在 tooltip 上，但不能不存在）。
//
// tap 为空时这格只读，退成一只 Box：字节序那件是把字节摆出来给你看，点它没有意义。
// 亮暗走绑定而不是 Element.Checked——那只是给读屏的状态，画面上这一格靠 Accent 底。
func cell(name string, glyph func() string, on func() bool, size float32, tap func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.Box()
	if tap != nil {
		b = kit.Press(ui.ButtonBase())
	}
	b = b.Label(name).Tooltip(name).Key(name).Style(s.Width(size), s.Height(size), s.Shrink(0),
		s.Radius(t.Radius), s.Justify(s.Center), s.Align(s.Center), s.BorderWidth(1))
	hot := kit.Hover(b)
	lit := func() bool { return on != nil && on() }
	b.Style(
		s.Background(func() s.Color {
			switch {
			case lit():
				return s.Palette.Accent
			case hot.Get():
				return s.Palette.SurfaceHover
			}
			return s.Palette.Surface
		}),
		s.BorderColor(func() s.Color {
			if lit() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}),
	).Children(func() {
		ui.Text(glyph).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.SingleLine(true),
			s.TextColor(func() s.Color {
				if lit() {
					return s.Palette.AccentText
				}
				return s.Palette.TextMuted
			}))
	})
	if tap != nil {
		kit.Click(b, sound.Tap, tap)
	}
}

// picker 画一排「宿主存的是值、按钮组要的是下标」的开关。
//
// ButtonGroup 收的是 items 里的下标，而工具绑的多半是宿主的枚举值：把那个数直接
// 递过去，越界就是装配期 panic。换算成一个本地下标又留下另一半问题——高亮读的是那个
// 裸指针，宿主自己改值时没有任何东西重画这一排。DynamicOn 让子树跟着信号重装，于是
// 点它和宿主改值落在同一颗高亮上，两条路都不用记得去戳谁。
//
// changed 是唯一的写回口：它把选中的那个值交给宿主（通常就是镜像信号的一次 Set）。
func picker(name string, words []string, values []int, live *ui.Signal[int], changed func(int)) {
	ui.DynamicOn(live.Get, func(v int) {
		sel := indexOf(values, v)
		ui.Row().Key(name).Style(s.Shrink(0)).Children(func() {
			button.ButtonGroup(words, &sel, button.ButtonGroupOptions{
				Changed: func(i int) { changed(values[i]) },
			})
		})
	})
}

// indexOf 找一个值在档位里的位置，认不得的退第一档——与各件对越界值的宽容同一条口径。
func indexOf(values []int, v int) int {
	for i, got := range values {
		if got == v {
			return i
		}
	}
	return 0
}

// paneColumn 是每个工具面板自己的那根竖轴。
//
// 面板区已经把 Build 包进带 InsetCard 内衬的滚动区（见 mainPane），所以这里只排
// 字段、不再套一层卡：两层内衬会把面板挤成一条，两层卡底则看不出面板到哪结束。
func paneColumn(gap float32, build func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(gap))).Children(build)
}

// fieldText 画一格等宽输入框，把它本身交回调用方。
//
// 等宽是必需的：十六进制、位串与 Base64 都要靠字符位置对，比例字里两个 1 与一个 W
// 同宽才谈得上「第 8 位」。label 一律给足，输入框自己不带可见标题时它就是无障碍名。
//
// 返回 *ui.TextInputElement 而不是 Element：OnChange、Placeholder 这些只管输入框的
// 方法挂在它身上，转成 Element 就把「打完这串字就去解析」那条路堵死了。
func fieldText(text *ui.Signal[string], label string) *ui.TextInputElement {
	in := ui.TextInput(text)
	in.Label(label).Tooltip(label).Style(s.Font("monospace"), s.Width(s.Fill))
	return in
}
