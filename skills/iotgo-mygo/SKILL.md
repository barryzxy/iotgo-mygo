---
name: iotgo-mygo
description: 在 IoTGo 系列桌面应用里使用 iotgo-mygo 设计系统库（github.com/barryzxy/iotgo-mygo）编写、评审或迁移 MyGo UI。凡涉及导入本库任意组件包（button/input/chart/data/diagram/agent/account/geo 等）、选择 Onevra/本库/MyGo 原生件、取图标（icon / icons/lucide / brand / flag）、安装主题 token、写无窗口 UI 测试、或让宿主 .qoder/rules 与本库源码对齐时使用。不用于修改 MyGo 本身。
---

# iotgo-mygo 设计系统

`github.com/barryzxy/iotgo-mygo` 是给 IoTGo 系列（serial/modbus/mqtt/bridge/issh/…）共用
的原生 MyGo UI 库。分工固定：**MyGo 管渲染、布局、输入、窗口**；**本库提供主题 token、
图标资产、以及建在 `ui.Element` 上的组件**；**宿主管业务状态、翻译文案、持久化与异步**。
本库是纯编译期依赖，只依赖 `github.com/egoist/mygo`（两处按包隔离的例外见
`references/packages.md`）。

用任何 API 前，先读版本匹配源码里的公开签名，**不要凭记忆脑补**字段/方法：

```sh
go list -m -f '{{.Dir}}' github.com/barryzxy/iotgo-mygo   # 本库组件与 examples/demo
go list -m -f '{{.Dir}}' github.com/egoist/mygo            # MyGo 的 docs/ 与 ui/
```

本库是设计系统库、不是可运行 App：想看某个件的活体效果，跑示例浏览器
`go run ./examples/demo`（示例不访问网络、设备或数据库）。

## 认知模型（最关键）

本库组件是**立即模式的绘制函数**，在每帧构建里以 `c *ui.Context` 为首参调用，返回
MyGo 的 `ui.Element` 句柄；它不是"声明式节点值"。

```go
ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
    btn := button.Ghost(c, translatedLabel)         // 组件在闭包内绘制，返回 ui.Element
    if btn.Clicked() { /* 只在构建里汇报事件，副作用交宿主 */ }
})
```

- **链式是规范用法**：件返回 `ui.Element`，故 `.Gap() .Padding() .Border() .Radius()
  .Background() .FontSize() .Grow() .Shrink() .Width() .Size() .Label() .Tooltip()` 可直接续写；
  微调样式优先链式，别为无谓样式多包一层 Box。
- **不要把 `pkg.XXX(...)` 的返回值当子元素列表**塞进 `Children(...)`；`Children` 接收 `func()`。
- 调用形态两类，**按具体函数走，不要"统一 Options"**：位置参数（`ProviderButton(c, label, icon)`、
  `ButtonGroup(c, items, selected)`）、必填 Options 结构体（`Badge(c, text, BadgeOptions{…})`、
  `FollowButton(c, on, FollowButtonOptions{…})`）。本库组件不采用 Onevra 那种变参 `opts...` 写法。
  事件与状态只有一套（MyGo）：`.Clicked() .Changed() .Hovered() .Submitted()`；值控件以指针绑定
  （`*bool`/`*string`/`*int`）。

## 生命周期红线（违反即崩溃/状态错乱）

- `ui.Element` 句柄仅在当前构建轮有效，**绝不跨帧保存**；跨帧状态放业务结构体字段、`ui.Handle`
  或 `ui.Local`。
- 有状态件（选择器、分段、输入框、Tabs、滚动位置等）之前先 `c.Key(...)`；按钮自身不配 key，
  key 其父容器。
- 主题由宿主根视图每帧 `theme.Apply(c, theme.Options{…})` 安装；**视图内部与组件绝不调用
  `SetTheme`**。颜色、圆角、间距一律读 `c.Theme()` / `theme.Palette()`，不要硬编码 hex。
- 构建同步跑在 UI 线程每帧；**构建里不启动后台/I/O/解析**。重活放别处算好，回主线程再请求帧。
- **一次性反馈只写在 `kit.WhenMoved(get, fn)` 里**（音效、写日志、回调宿主）：`ui.Watch` 在登记那一趟
  就跑一次 apply，且交给回调的 prev 是零值，宿主整页重装配时会把「本来就是这个值」当成刚发生的一次
  动作——页面自己出声、宿主回调被白调。要每趟对齐宿主指针的镜像回写仍用 `ui.Watch`。
  守卫：`internal/archtest` 的 cueWatch（禁止 `sound.Play` 出现在 `ui.Watch` 回调直接体内）。

## 图标与文案

图标分四包，**别把彩色素材与单色线条件混用**：

- `icon`：按 kebab 名取内嵌 Lucide 原始 SVG（`Must`/`Filled`/`Names`），2159 个单色线条件。
- `icons/lucide`：自研函数表 `func Xxx() *ui.SVG`，编译期即名，解析一次缓存。
- `brand`：AI 服务商彩色 logo 资产包（`Has`/`Get`/`Lookup`/`Names`），svg 默认为空。
- `flag`：国旗 + 国家元数据资产包（`Get`/`Lookup`/`CodeByName`/`Countries`），svg 默认为空。

细节与语义→图标基准映射见 `references/icons.md`。

**文案契约**：本库不调用任何 `T()`/`Tf()`，宿主在调用时把已翻译字符串传入，并给可交互件
非空 label（否则 panic）。新增图标按钮若引入新英文 key，由**宿主仓**同步其
`internal/i18n/zh_cn.go`。红线：icon-only 必须带无障碍 label；图标语义唯一稳定（橡皮擦清空
当前显示 ≠ 垃圾桶删除已存条目）；高危动作不能只靠图标+颜色。

## 间距：只有一套口径

`theme.Space(n)` 是长度的唯一来源（随密度收放），容器留白则再往上抽一层：`theme.Inset` 六档
（`theme/inset.go`）按**角色**而不是按件给默认内衬，用法是展开
`.Padding(theme.InsetCard.Pad(c))`；**一档一个数、四边相同**，不再有纵横两个值。

`InsetBadge`(4) → `InsetChip`(8) → `InsetBar`(10) → `InsetRow`(12) → `InsetCard`(14) →
`InsetSection`(22)，括号里是默认 DIP。新增容器类件时先选角色再取档，不要回到
`Padding(t.Space(3))` 这类一次性数字；单侧留白（满幅横杆左右交给外壳 gutter、避让强调色块）
在调用方写四值 `Padding(pad, pad, pad, pad+t.Space(3))`。档位表与适用面见
`README.md`「容器内边距的六个档位」。

两个口径管不到控件：`ui.ButtonBase`/`RadioBase`/`CheckboxBase`/`ToggleBase` 的 `Padding` 属于
「工具条脸等高」契约，换成 `Inset*` 会破同排等高；`kit.Card` 只给表面不给内衬（满幅内容的卡故意
贴着边框排布）。守卫：`theme/inset_test.go` 与 `components/container_insets_test.go`。

页面最外层的横向留白不属于这六档：用 `shell.Gutter()`（16 DIP），它和 header 标题槽是同一个数；
宿主不要各页写死 `pagePad = 40`，那会把内容推离标题、看起来被缩进两次。

设置页的版式定在 `form.SettingsPage` 里：左分类栏自取材质与 1 DIP 分隔线（`InsetCard` 内衬），
右内容区取 `InsetSection`，两边各自滚动；宽控件用 `SettingsItem.Stacked`/`Setting.Stacked` 竖排到
文字下方占满行宽，而不是在宿主侧用 `Width(260)` 包一层伪装竖排。守卫：`form/settings_page_test.go`。

## 分包与分层

各组件包按 tier 组织，**只允许向下 import**（`to < from`），由 `internal/archtest` 校验：
0 资产/音效（icon·brand·flag·sound·theme）→ 1 纯逻辑（kit·series·ansi·flow）→ 2-5 组件类目 →
6 示例 → 7 命令。类目包（tier 2-5）沿用"一文件一个导出组件、文件名=蛇形件名、首参名 c"的约束。
完整包表与 tier 细则见 `references/packages.md`。算术/解析类逻辑放 tier-1 纯函数包并单测，
UI 层只绘制与事件。

## 测试与校验

无窗口优先：用 `ui.NewTester` + `newTestApp`，以无障碍 label 找元素后 `Click`/`Key` 断言状态。
按 AGENTS.md **只为真正会坏的行为写测试**（输入→状态、纯逻辑、刚修的回归、帧预算），不测
"某串标签有没有上屏"。UI 新测试跑 `-count=5` 消除偶发。提交前从模块目录执行：

```sh
gofmt -l .
go vet ./...
go test ./internal/...
go test ./...
go build ./...
```

`gofmt -l .` 必须为空。详见 `references/testing.md`。

## 接入宿主

在宿主 `go.mod` 加 `replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo`，导入所需包，
根视图每帧 `theme.Apply`。宿主 `.qoder/rules/mygo.md` 应以本文为唯一权威来源，只保留该宿主特有
的 `ui_kit.go` 封装与领域图标偏好，避免与本库源码脱节。
