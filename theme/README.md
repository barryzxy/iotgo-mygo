# theme

本库的 token 层。组件不散写色值、毫秒数与像素，一律从这里取。

分两层，取用方式不同：

- **颜色**属于窗口：`Palette()` 在装配时从当前窗口那一份主题现算（离屏或先拿着
  一份主题时用 `PaletteOf(t)`），因此一个窗口浅色、另一个深色互不干扰。
  它用 `ui.Untrack` 读主题，**不订阅**主题变化：宿主装了新主题，
  要把受影响的子树重画一轮，拿到的才是新色。接 `shell` 的窗口不用管——
  `Theme` 钩子交回的主题与上一份逐字段不等时，外壳会把页面与头部的宿主内容
  重画一轮；自己开窗的要把主题档位记成一条信号，由 `ui.DynamicOn` 重画
  （`examples/demo` 的那条 `rev` 就是这个做法）。
- **设计语言**（度量、字阶、动效、效果、投影）是进程级快照：宿主启动时
  `Use` 发布一次，组件只读快照，不在构建路径上重算派生值。

## 安装主题

主题由宿主安装，视图内部不调用 `SetTheme`。接 shell 的窗口把 `For` 交给 `Theme` 钩子：
外壳在装配前问一次，读到变化（明暗、强调色、密度）再问，视图里不写安装——
宿主自己的窗口就是这个做法（`Content` 与 `Theme` 都是 `func()`，不接 `*ui.Context`）：

```go
shell.NewWindow(shell.WindowOptions{
    Title:   "示例",
    Theme:   func() *ui.Theme { return theme.For(theme.Options{Accent: &accent}) },
    Content: func() { /* ... 绘制 ... */ },
})
```

自己开窗的宿主在根视图装一次：

```go
mygo.NewWindow(mygo.WindowOptions{Content: ui.View(func() {
    theme.Apply(theme.Options{Accent: &accent})
    // ... 绘制
})})
```

`Apply` 装同一份主题是空操作（`For` 的结果与当前主题逐字段相等时不 `SetTheme`），
所以重复调用不会额外分配主题。只想拿到主题对象自己交给 shell 时用 `For`。

1.0 的视图每个窗口只跑一次，没有「下一帧自然重算」这回事：主题档位由宿主管，
装了新主题就要把跟着换脸的子树重画（接 shell 的由外壳代劳，见上面那条；
自己开窗的照 `rev` 的做法）。重画会把那一块的节点状态从头开始，滚动位置想留住
就把它放在宿主手里（`layout.ScrollArea` 的 `State`）。

### Options

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Base` | `*ui.Theme` | 显式起点（如强制明暗的 `theme.Base(dark)`）；留空从 `c.Theme()` 派生，给了仍按 `c.Preferences()` 跟随桌面 |
| `Accent` | `*s.Color` | 覆盖主色，并重算 `AccentHover/Pressed`、`Selection`、`Focus`、`AccentText`；`A == 0` 时保留基色 |
| `FontSize` | `float32` | 绝对 DIP，设了就不再随系统文字缩放；0 跟随 `c.Theme()` |
| `Radius` | `float32` | 圆角基准，同上（0 时再看设计语言的 `Metrics().Radius`） |
| `Font` | `string` | 字体栈，逗号分隔；MyGo 认识 `system-ui`、`monospace` 这类通用名 |
| `ThinScrollbars` | `bool` | 缩细视觉滑块，轨道宽度不变 |

`WithAccent(base, accent)` 可单独使用：返回副本，保证 `AccentText` 与 `Accent`
的对比度 ≥ 4.5（线性化 sRGB / WCAG）。

## 颜色

```go
col := theme.Palette()            // 语义色集合
col := theme.PaletteOf(t)         // 手上已有一份 ui.Theme 时（测试、离屏）
bg, fg := col.StatusColors(theme.StatusWarning) // 软底 + 可读前景
solid, ink := col.Solid(theme.StatusDanger)     // 实底 + 实底上的文字
tintBg, tintFg := col.Tint(someColor)           // 任意色压成软底
```

字段命名对齐常见设计系统（`Background`/`Foreground`/`Surface`/`Card`/`Popover`/
`Muted`/`Subtle*`/`Selected`/`Border`/`Input`/`Primary`/`Ring`/`Selection`/
`Backdrop`/`Scrollbar`/`Inverse`/`Link` …）。三条约定：

- `Subtle`、`SubtleHover`、`SubtlePress`、`Selected`、`Backdrop` 是**半透明**色，
  要画在卡片或浮层上；判断对比度前先 `Over` 到实底再量。
- `Solid` 用于状态点、徽标计数这种要一眼看到的；`StatusColors` 用于 Badge、Alert
  这种说明发生了什么的面板。
- `MutedForeground` 与 `Tint` 的前景都保证在自身底色上对比度 ≥ 4.5，
  推不出来就退回正文色，宁可少一点色相。

## 设计语言

```go
lang := theme.Default()
lang.Motion.Page = 200 * time.Millisecond
lang.Typography.Sans = "Source Han Sans SC, system-ui"
if err := theme.Use(lang); err != nil { /* 负时长会被拒绝，且不发布 */ }
```

- `Use` 只校验会让 MyGo panic 的值（时长为负）；参考字号、字体栈、字阶角色与
  循环周期留 0 时补齐内置值，其余按原样发布。想只改一项又不丢别的，先 `Current()`
  取回副本再改。
- 时长留 0 表示「立刻到位」，读取时归一成 `instant`，不会拿到 MyGo 默认的 500ms 弹簧。

访问器（都按主题字号缩放，参考字号是 `Metrics().TextBase`）：

| 访问器 | 用途 |
| --- | --- |
| `Height(ShapeButton, SizeMD)` | 各族各档控件高度 |
| `Icon(SizeSM)` | 图标边长 |
| `Edge()` | 分隔线宽度 |
| `RadiiOf()` / `Radius(RadiusLg)` | 圆角刻度，按**偏移**派生，基准变大时小圆角不被顶大 |
| `Style(RoleH2).Apply(el)` | 字阶：字号、字重、行高、字距、字体栈 |
| `Scale(24)` / `TextScale()` | 把参考 DIP 换算成当前 DIP |
| `SansFont()` / `HeadingFont()` / `MonoFont()` | 字体栈 |
| `Space(2.5)` / `FontSize(0.85)` | 间距与字号（em 倍数），直接交给 `s.Padding` 等 |

它们都不收参数：密度与字号从当前窗口这一帧的 `c.Theme()` 里读，所以只能在绘制轮
（视图、绑定、处理器）里调，不能拿 `const` 存起来。

## 动效

1.0 的动画值是 `*ui.Animated`：给它一个「该到哪」的函数与一条 `ui.Animation`，
把它挂在样式上，窗口只在它移动的那些帧要重画。档位从本库取，毫秒与曲线不在组件里散写：

```go
// 位移/尺寸这类几何变化：交给 LivePose，它跟着画，不每帧重建一个样式
slide := ui.AnimateTo(func() float32 {
    if opened() {
        return 8 // DIP
    }
    return 0
}, theme.Anim(theme.MotionPopup))
el.Style(ui.LivePose(ui.AnimatedPose{Y: slide}))

// 只改透明度：theme.Fade 带 NonMotion，要求减少动效时仍然淡入淡出
fade := ui.AnimateTo(func() float32 {
    if show() {
        return 1
    }
    return 0
}, theme.Fade(theme.MotionState))
el.Style(s.Opacity(fade.Get))

// 离开：更短、落在毫秒、EaseExit
out := ui.AnimateTo(func() float32 { return 0 }, theme.Out(theme.MotionPopup))

// 不做动画的一帧到位（降级路径）
now := ui.AnimateTo(func() float32 { return target }, theme.Instant())
```

已经握在一个变量里的动画值还能 `Set(target)`（用建它时的动画走）与
`Animate(target, anim)`（换一条曲线），而 `Jump(v)` 直接落值、不动画；
`Instant()` 是给那些仍然走动画值的降级路径用的——传 0 时长会让 MyGo 改用默认的
500ms 弹簧。颜色用 `ui.AnimateColorTo(func() s.Color { … }, theme.Fade(kind))`。

档位：`MotionState`（原地换态）、`MotionReveal`（展开收起）、`MotionShift`（让位）、
`MotionRoll`（数字翻滚）、`MotionPage`（翻页）、`MotionPopup`（锚定浮层）、
`MotionDialog`（模态）、`MotionDrawer`（抽屉）、`MotionResize`（尺寸变化）。
`Fade`/`FadeOut` 带 `NonMotion`：桌面要求减少动效时空间位移消失，但淡入淡出保留。

## 投影

```go
theme.Paint(ui.Box(), theme.LayerOverlay)  // 装上该层的投影
theme.ShadowsOf(theme.LayerTooltip)        // 只要投影列表（返回值是副本）
```

层次：`LayerCard`（静态面）、`LayerField`（描边控件）、`LayerOverlay`（浮层）、
`LayerTooltip`（气泡）、`LayerPanel`（可拖动面板）。明暗分开取用。
