# theme

为 Onevra shell 提供 `Theme` 钩子函数，桥接系统偏好与自定义强调色。

## 用法

在 `plain.NewShell` 或 `sidebar.NewShell` 的 `ShellOptions.Theme` 字段中使用：

```go
Theme: func(c *ui.Context) *ui.Theme {
    return theme.For(c, theme.Options{
        Accent:        &m.accent,   // nil 则使用 Onevra 默认强调色
        ThinScrollbars: true,       // 缩细滚动条滑块
    })
},
```

## WithAccent

直接修改任意 `*ui.Theme` 副本，不影响原始主题：

```go
modified := theme.WithAccent(base, ui.RGB(114, 46, 209))
```

函数保证 `AccentText` 与 `Accent` 对比度 ≥ 4.5（线性化 sRGB 计算）。

## Options 字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Accent` | `*ui.Color` | 非 nil 时覆盖强调色；nil 使用 Onevra 默认 |
| `ThinScrollbars` | `bool` | 为 true 时缩小滚动条滑块宽度，轨道宽度不变 |
