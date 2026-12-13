package appkit

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/egoist/mygo/ui"
)

// Choose 是宿主 choose 的对应面：label 做无障碍名，key 做身份。
//
// 宿主习惯把字段名同时当 label 与 key 传（`choose("slave", ...)`），两个参数一并
// 给出即可；key 必须在本父容器内唯一，MyGo 把同级的重复 key 当作 bug，所以库内
// 不替调用方编一个临时身份。
//
// onChange 是 1.0 对「返回值报变更」的替代：视图只跑一次，没有人会在下一次构建
// 里回头看一个 bool。选中的新值既写进 selected 指向的变量，也交给这个回调——
// 宿主自己的界面要跟着变，靠的是回调里写自己的信号，而不是重新读指针。
func Choose[T comparable](key, label string, selected *T, values []T, text func(T) string, onChange func(T), o ChooseOptions) ui.Element {
	return chooseBox(key, label, 0, false, selected, values, text, onChange, o)
}

// ChooseFixed 把框钉在给定宽度上。
//
// 工具条场景必须用它：`Grow(1)` 在横向行里会把下拉撑到几百像素，
// 挤压同排的其它控件（宿主 ui_kit 的原始注释，此处照搬以免丢失）。
func ChooseFixed[T comparable](key, label string, width float32, selected *T, values []T, text func(T) string, onChange func(T), o ChooseOptions) ui.Element {
	return chooseBox(key, label, width, false, selected, values, text, onChange, o)
}

// ChooseSearch 面向长列表，弹层顶部带过滤框。
func ChooseSearch[T comparable](key, label string, selected *T, values []T, text func(T) string, onChange func(T), o ChooseOptions) ui.Element {
	return chooseBox(key, label, 0, true, selected, values, text, onChange, o)
}

// ChooseSearchFixed 是带过滤框又钉住宽度的那一版，工具条上的端口列表用它。
func ChooseSearchFixed[T comparable](key, label string, width float32, selected *T, values []T, text func(T) string, onChange func(T), o ChooseOptions) ui.Element {
	return chooseBox(key, label, width, true, selected, values, text, onChange, o)
}

// ChooseOptions 是宿主带进来、跨一次重装配仍然有效的东西。
//
// Open 让宿主持有弹层的开合：1.0 的视图重建一次，库件自己造的 open 就跟着旧树
// 一起没了，操作员还没选，弹层已经合上；宿主给了信号，重建之后还是开着，也因此
// 看得见「有没有弹层开着」。不给也行——门面本来就把 key 交给了库，库会拿它当身份
// 自己记住开合（见 choice.SelectOptions.Ident），两种记法都留着是因为宿主往往真的
// 需要那个可见的状态。
//
// Words 是过滤弹层里那两句可以换掉的话，只有 ChooseSearch* 画它们。
type ChooseOptions struct {
	Open  *ui.Signal[bool]
	Words ChooseWords
}

// ChooseWords 是过滤弹层里那两句可以换掉的话：Placeholder 做过滤框的提示与
// 无障碍名，Empty 是没有候选时的说明。库不认识翻译，宿主按自己的语言传；
// 留空就用 choice.Select 的内置值（“Search”/“No results”）。
// 只有带过滤框的那两个门面需要它，普通 Choose 不画这两行。
type ChooseWords struct {
	Placeholder string
	Empty       string
}

// chooseBox 是四个门面共用的底座，样式一律走 choice.Select。
//
// 宽度为 0 时交还给 Select 的自适应；过滤、占位与空态文案都由 Select 处理，
// 宿主层不再自己画一套 popup，避免出现两种下拉外观。
//
// key 同时交给 Select 做身份（Ident）：宿主把整页包在 ui.DynamicOn 里重装配时，
// 每半秒一格 rev 就把刚点开的弹层连同它自己的信号一起拆掉，操作员看到的是
// 「点开一闪就关」。key 在同一个父容器里必须唯一是 MyGo 的规矩，这里再要求它
// 在同一扇窗口里唯一——两个同 key 的下拉同时挂着会共用一个弹层。
func chooseBox[T comparable](key, label string, width float32, search bool, selected *T, values []T, text func(T) string, onChange func(T), o ChooseOptions) ui.Element {
	return choice.Select(label, choice.SelectOptions[T]{
		Items:       values,
		Text:        text,
		Selected:    selected,
		Width:       width,
		Search:      search,
		Placeholder: o.Words.Placeholder,
		Empty:       o.Words.Empty,
		Open:        o.Open,
		Ident:       key,
		Changed: func(v T) {
			if onChange != nil {
				onChange(v)
			}
		},
	}).Key(key)
}
