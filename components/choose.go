package components

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/egoist/mygo/ui"
)

// Choose 是宿主 choose 的对应面：label 做无障碍名，key 做身份。
//
// 宿主习惯把字段名同时当 label 与 key 传（`choose(c, "slave", ...)`），
// 迁移时两个参数一并给出即可；key 必须在本父容器内唯一，MyGo 把同级的重复
// key 当作 bug，所以库内不替调用方编一个临时身份。
func Choose[T comparable](key, label string, selected *T, values []T, text func(T) string) bool {
	return chooseBox(key, label, 0, false, selected, values, text)
}

// ChooseFixed 把框钉在给定宽度上。
//
// 工具条场景必须用它：`Grow(1)` 在横向行里会把下拉撑到几百像素，
// 挤压同排的其它控件（宿主 ui_kit 的原始注释，此处照搬以免丢失）。
func ChooseFixed[T comparable](key, label string, width float32, selected *T, values []T, text func(T) string) bool {
	return chooseBox(key, label, width, false, selected, values, text)
}

// ChooseSearch 面向长列表，弹层顶部带过滤框。
func ChooseSearch[T comparable](key, label string, selected *T, values []T, text func(T) string, words ...ChooseWords) bool {
	return chooseBox(key, label, 0, true, selected, values, text, words...)
}

// ChooseSearchFixed 是带过滤框又钉住宽度的那一版，工具条上的端口列表用它。
func ChooseSearchFixed[T comparable](key, label string, width float32, selected *T, values []T, text func(T) string, words ...ChooseWords) bool {
	return chooseBox(key, label, width, true, selected, values, text, words...)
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
func chooseBox[T comparable](key, label string, width float32, search bool, selected *T, values []T, text func(T) string, words ...ChooseWords) bool {
	c := ui.Current()
	var w ChooseWords
	if len(words) > 0 {
		w = words[0]
	}
	changed := false
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	choice.Select(c.Key(key), label, choice.SelectOptions[T]{
		Items:       values,
		Text:        text,
		Selected:    selected,
		Width:       width,
		Search:      search,
		Placeholder: w.Placeholder,
		Empty:       w.Empty,
		Changed:     func(T) { changed = true },
	})
	return changed
}
