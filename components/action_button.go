package components

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/egoist/mygo/ui"
)

// ActionButtonOptions 是 ActionButton 的外观参数。动作的四要素——名字、键位、
// 能不能做、做了什么——都取自 hotkey.Bindings 里的那条记录，这里只说画成什么样。
type ActionButtonOptions struct {
	// Variant 选表面处理，零值与 button.Button 同口径（实心强调色）。
	Variant button.ButtonVariant
	// Icon 是前置图标的 kebab 名。图标不顶替文字：无障碍名仍是动作的 Label。
	Icon string
	// Disabled 是表之外的临时禁用，例如这一页还没就绪、上一次的活儿还没完。
	Disabled bool
	// Busy 转圈并吞掉点击，脸上的角标同时让位给 spinner。
	Busy bool
	// Full 让按钮铺满所在行。
	Full bool
	// Dense 用工具条的紧凑内衬。
	Dense bool
	// Tip 是补充说明，多用来交代为什么不能点。动作绑了键时，它排在
	// 「动作名 (F1)」之后；没绑键时顶掉动作自带的 Hint。
	Tip string
}

// ActionButton 画一个表驱动的动作按钮：标签、键串、禁用态、点击要做的事，
// 四样都从 hotkey.Bindings 里那条 Action 取。
//
// 为什么要收成一件：宿主自己拼这四样时，它们会长在四个地方——按钮标签写一遍、
// ButtonOptions.Keys 抄一遍、btn.Disabled 再判一遍、点击回调里又跑一遍动作。
// 用户在设置页改了键，只有标签那处不受影响，其余都可能留下旧值；「脸上灰着但
// 处理器照跑」这种洞，也正是分散写法必然漏掉的那一格。
//
// 点击跑的就是按键跑的同一个 Run：一个动作只有一处实现，鼠标与键盘不会分叉。
// 本件自己不听键——c.Shortcut 是消费式的，一次只给一个控件，键位派发只归
// Bindings.Dispatch 那一处。
//
// 键串怎么显示由 button.Button 按键形分档：裸单键贴在脸左上角，组合键只并进
// tooltip 并在按住揭示键时浮出。本件不判断键形，也就不再抄一套分档规则。
//
// 元素以动作 ID 定身份，宿主不必再 c.Key(...)。返回的元素只在当前绘制轮有效，
// 要跨帧的状态放模型字段，别存这个元素。
//
// Usage:
//
//	btn := components.ActionButton(c, a.bindings, "comm.toggle", components.ActionButtonOptions{
//		Variant: button.ButtonSolid, Icon: "plug",
//	})
//	btn.Grow(1)
func ActionButton(b *hotkey.Bindings, id string, o ActionButtonOptions) ui.Element {
	c := ui.Current()
	if b == nil {
		panic("components: ActionButton needs a *hotkey.Bindings to read the action from")
	}
	a, ok := b.Get(id)
	if !ok {
		// 打错的 ID 不该安静地画出一个空位：界面上凭空少一个按钮，比崩在这里难查得多。
		panic("components: no action is registered under " + id)
	}
	keys := b.KeysOf(id)
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	el := button.Button(c.Key(id), a.Label, button.ButtonOptions{
		Variant:  o.Variant,
		Icon:     o.Icon,
		Busy:     o.Busy,
		Disabled: o.Disabled || !a.Available(),
		Full:     o.Full,
		Dense:    o.Dense,
		Keys:     keys,
	})
	// Button 绑了键就自带「动作名 (F1)」，这里只补它说不出来的那半句：为什么不能点。
	tip := o.Tip
	switch {
	case tip == "" && keys != "":
		// 有键串就够了，Button 已经说过。
	case tip == "":
		tip = a.Hint // 没绑键也没补充说明时，让清单里那句话来当 tooltip
	case keys != "":
		tip = hotkey.Tip(a.Label, keys, hotkey.Auto) + " · " + tip
	}
	if tip != "" {
		el.Tooltip(tip)
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	el.OnClick(func() {
		if a.Run != nil {
			a.Run()
		}
	})
	return el
}
