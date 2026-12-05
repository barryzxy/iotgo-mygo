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

// TabsResult 是宿主习惯的返回形状。
//
// navigation.TabBar 受类目层签名约束只能返回 `(root, panel)` 并用回调汇报事件；
// 宿主从 tabsx 迁移过来时读的是 struct 字段，这一层就是把两者对上。
type TabsResult struct {
	Root    ui.Element
	List    ui.Element
	Changed bool
	Closed  int
	Added   bool
}

// Tabs 画一页页签并把事件收进 TabsResult。
//
// 三个布尔/整数字段是在调用方自己的回调之后再置位的：宿主既可能只读结果，
// 也可能像 ClosableTabs 那样在回调里改页签数组，两条路都得留通。
func Tabs(c *ui.Context, selected *int, items []TabItem, o TabsOptions) TabsResult {
	res := TabsResult{Closed: -1}
	changed, closed, added := o.TabBarOptions.Changed, o.TabBarOptions.Closed, o.TabBarOptions.Added
	o.TabBarOptions.Close = orDefaultStr(o.Words.Close, o.TabBarOptions.Close)
	o.TabBarOptions.Add = orDefaultStr(o.Words.Add, o.TabBarOptions.Add)
	o.TabBarOptions.More = orDefaultStr(o.Words.More, o.TabBarOptions.More)
	o.TabBarOptions.Changed = func(i int) {
		if changed != nil {
			changed(i)
		}
		res.Changed = true
	}
	o.TabBarOptions.Closed = func(i int) {
		if closed != nil {
			closed(i)
		}
		res.Closed = i
	}
	o.TabBarOptions.Added = func() {
		if added != nil {
			added()
		}
		res.Added = true
	}
	res.Root, res.List = navigation.TabBar(c, selected, items, o.TabBarOptions)
	return res
}
