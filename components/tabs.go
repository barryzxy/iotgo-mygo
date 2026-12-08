package components

import (
	"github.com/barryzxy/iotgo-mygo/navigation"
	"github.com/egoist/mygo/ui"
)

// TabItem 是单个页签，Icon 走 kebab 名字符串。
type TabItem = navigation.TabItem

// TabWords 是三个操作按钮的译文，留空由引擎给默认词。
//
// 宿主 appTabs 的唯一职责就是往这里填 T() 结果，库层不做翻译。
type TabWords struct {
	Close string
	Add   string
	More  string
}

// TabsOptions 直接内嵌 navigation 的选项，不重抄字段。
//
// 内嵌而不是别名：宿主只需要 `Options{Type: tabsx.Segment}` 这类写法，
// 少一层翻译就少一处会和引擎字段漂移的地方。
type TabsOptions struct {
	navigation.TabBarOptions
	Words TabWords
}

// TabsResult 是宿主习惯的返回形状：页签条的两颗根元素。
//
// 1.0 之后这里只剩元素。原来的 Changed/Closed/Added 收在返回的结构体里，
// 但回调是在之后某一次点击里跑的，那时结构体早就被复制出去返回了——宿主
// 永远只能读到零值。三件事因此原样交给 navigation.TabBar 的回调，
// 宿主在自己的 Changed/Closed/Added 里改状态。
type TabsResult struct {
	Root ui.Element
	List ui.Element
}

// Tabs 画一页页签，事件直通宿主给的回调。
func Tabs(selected *int, items []TabItem, o TabsOptions) TabsResult {
	o.TabBarOptions.Close = orDefaultStr(o.Words.Close, o.TabBarOptions.Close)
	o.TabBarOptions.Add = orDefaultStr(o.Words.Add, o.TabBarOptions.Add)
	o.TabBarOptions.More = orDefaultStr(o.Words.More, o.TabBarOptions.More)
	root, list := navigation.TabBar(selected, items, o.TabBarOptions)
	return TabsResult{Root: root, List: list}
}
