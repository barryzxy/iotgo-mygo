# theme

本库的 token 层。组件不散写色值、毫秒数与像素，一律从这里取。

分两层，取用方式不同：

- **颜色**属于窗口：`Palette(c)` 每帧从 `c.Theme()` 现算，因此明暗、系统强调色、
  高对比度变化即时生效，多窗口互不污染。
- **设计语言**（度量、字阶、动效、效果、投影）是进程级快照：宿主启动时
  `Use` 发布一次，组件每帧只读快照，不在构建路径上重算派生值。

## 安装主题

主题由宿主根视图（或 shell 的 `Theme` 钩子）每帧安装，视图内部不调用 `SetTheme`：

```go
mygo.NewWindow(mygo.WindowOptions{Content: ui.View(func(c *ui.Context) {
    theme.Apply(c, theme.Options{Accent: &accent})
    // ... 绘制
})})
```

`Apply` 装同一份主题是空操作（`For` 的结果与当前主题逐字段相等时不 `SetTheme`），
所以可以每帧调用而不额外分配主题。只想拿到主题对象自己交给 shell 时用 `For`。

### Options

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Accent` | `*ui.Color` | 覆盖主色，并重算 `AccentHover/Pressed`、`Selection`、`Focus`、`AccentText`；`A == 0` 时保留基色 |
| `FontSize` | `float32` | 绝对 DIP，设了就不再随系统文字缩放；0 跟随 `c.Theme()` |
| `Radius` | `float32` | 圆角基准，同上 |
| `Font` | `string` | 字体栈，逗号分隔；MyGo 认识 `system-ui`、`monospace` 这类通用名 |
| `ThinScrollbars` | `bool` | 缩细视觉滑块，轨道宽度不变 |

`WithAccent(base, accent)` 可单独使用：返回副本，保证 `AccentText` 与 `Accent`
的对比度 ≥ 4.5（线性化 sRGB / WCAG）。

## 颜色

```go
col := theme.Palette(c)          // 语义色集合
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
| `Height(c, ShapeButton, SizeMD)` | 各族各档控件高度 |
| `Icon(c, SizeSM)` | 图标边长 |
| `Edge(c)` | 分隔线宽度 |
| `RadiiOf(c)` / `Radius(c, RadiusLg)` | 圆角刻度，按**偏移**派生，基准变大时小圆角不被顶大 |
| `Style(c, RoleH2).Apply(el)` | 字阶：字号、字重、行高、字距、字体栈 |
| `Scale(c, 24)` / `TextScale(c)` | 把参考 DIP 换算成当前 DIP |
| `SansFont()` / `HeadingFont()` / `MonoFont()` | 字体栈 |

## 动效

```go
el.AnimateTo("x", target, theme.Anim(theme.MotionPopup))     // 位移/尺寸等空间变化
el.AnimateTo("fade", 1, theme.Fade(theme.MotionState))       // 只改透明度或颜色
el.AnimateTo("x", 0, theme.Out(theme.MotionPopup))           // 离开：更短、落在毫秒、EaseExit
el.AnimateTo("x", v, theme.Instant())                        // 不做动画的一帧到位
```

`Jump(key, value)` 也能直接落值；`Instant()` 是给那些仍然走 `AnimateTo`
的降级路径用的——传 0 时长会让 MyGo 改用默认的 500ms 弹簧。

档位：`MotionState`（原地换态）、`MotionReveal`（展开收起）、`MotionShift`（让位）、
`MotionRoll`（数字翻滚）、`MotionPage`（翻页）、`MotionPopup`（锚定浮层）、
`MotionDialog`（模态）、`MotionDrawer`（抽屉）、`MotionResize`（尺寸变化）。
`Fade`/`FadeOut` 带 `NonMotion`：桌面要求减少动效时空间位移消失，但淡入淡出保留。

## 投影

```go
theme.Paint(ui.Box(c), c, theme.LayerOverlay)  // 装上该层的投影
theme.ShadowsOf(c, theme.LayerTooltip)         // 只要投影列表（返回值是副本）
```

层次：`LayerCard`（静态面）、`LayerField`（描边控件）、`LayerOverlay`（浮层）、
`LayerTooltip`（气泡）、`LayerPanel`（可拖动面板）。明暗分开取用。
