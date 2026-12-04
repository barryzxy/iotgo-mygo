# tabsx

纯 MyGo 实现的页签组件，不依赖 Onevra。

## 主要功能

- 五种样式：`Line`、`Bar`、`Card`、`Segment`、`Highlight`
- 可关闭 / 可新增页签，带溢出菜单
- 键盘左右方向键切换，Ctrl+PageUp/Down 跳首尾
- `Options.BeforeLeave` 拦截切换（保存确认等）
- `Options.Words` 由宿主翻译后传入，无内置语言状态
- 插槽（`LeadingSlot` / `TrailingSlot` / `TabExtra`）

## 基本用法

```go
result := tabsx.Tabs(c.Key("pages"), &m.selected, m.items, tabsx.Options{
    Type:     tabsx.Card,
    Closable: true,
    Addable:  true,
    Words:    tabsx.Words{Close: "关闭", Add: "新增", More: "更多"},
    Layout:   func(e ui.Element) { e.FillWidth() },
})
if result.Closed >= 0 {
    m.items = slices.Delete(m.items, result.Closed, result.Closed+1)
}
if result.Added {
    m.items = append(m.items, tabsx.Item{Label: fmt.Sprintf("页 %d", len(m.items)+1)})
}
```

## 生命周期

`tabsx.Result` 只在当前构建轮有效，不得保存到模型中。
