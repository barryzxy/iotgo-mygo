# 写界面时的规则

`github.com/barryzxy/iotgo-mygo` 是给 IoTGo 系列共用的原生 MyGo UI 库。分工固定：**MyGo 管渲染、布局、输入、窗口**；**本库提供主题 token、图标资产、以及建在 `ui.Element` 上的组件**；**宿主管业务状态、翻译文案、持久化与异步**。本库是纯编译期依赖，只依赖 `github.com/egoist/mygo`（两处按包隔离的例外见 [packages.md](packages.md)）。

用任何 API 前，先读版本匹配源码里的公开签名，不要凭记忆补字段：

```sh
go list -m -f '{{.Dir}}' github.com/barryzxy/iotgo-mygo
go list -m -f '{{.Dir}}' github.com/egoist/mygo
```

活体效果跑 `go run ./examples/demo`。示例不访问网络、设备或数据库。

## 认知模型

本库对齐 **MyGo 1.0**（保留式、基于信号）：视图 `func()` 只装配一次；需要上下文时 `c := ui.Current()`。元素挂载后常驻，只有绑到信号的属性才会更新。迁移细则见 https://mygo.run/zh/docs/ui/migration 。

```go
import s "github.com/egoist/mygo/style"

ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
    button.Ghost(translatedLabel).OnClick(func() { /* 副作用交宿主 */ })
})
```

- 样式用 `.Style(s.…)`。悬停/按下用 `s.Hover` / `s.Pressed`，不要轮询 `.Hovered()`。
- 变化中的分支用 `ui.Show` / `ui.For` / `ui.Dynamic` / `ui.DynamicOn`。不要在视图主体里用依赖可变状态的普通 `if`/`for`。
- 整页包在 `ui.DynamicOn(rev)`、又有通信/轮询在推 rev 时，用 `ui.DynamicOn(kit.Hold(rev.Get), …)`（或 `appkit.Hold`）。库件弹层已 `TrackOpen`；Hold 在**本窗口**的弹层开着时挡住重装（另一扇窗口的下拉不关这里的事），避免拆层再建闪烁。Hold 要在它服务的那扇窗口里建，即写在 `ui.DynamicOn(...)` 的入参处，不要提前存到字段里跨窗用。不要在宿主再给每个下拉另闸 redraw。
- 状态优先 `ui.NewSignal` / `ui.NewMemo`。许多公开 API 仍接受宿主 `*bool`/`*string`/`*int`，内部镜像成信号。
- 事件用 `OnClick` / `OnChange` / `OnSubmit` / `OnHover`。
- `Children` 接收 `func()`，不要把 `pkg.XXX(...)` 的返回值当子元素列表塞进去。
- 调用按具体函数走：位置参数，或末位 Options 结构体。不用变参 `opts...`。

## 生命周期

- 跨帧状态放业务字段或 `*ui.Signal`。不要 `ui.Local` / `ui.Handle`。
- 有状态件在元素上 `.Key(...)`（建好之后再 Key）。按钮自身通常不配 key，key 其父容器。
- 主题由宿主根视图 `theme.Apply(...)` 安装。组件内不 `SetTheme`。颜色用 `s.Palette` / `ui.Untrack(c.Theme)`。构造颜色用 `s.RGB` / `s.Hex`。
- 装配与绑定在 UI 线程。装配里不启动后台 I/O。goroutine 里改 UI 用事先拿到的 `c.Post`。
- 一次性反馈只写在 `kit.WhenMoved(get, fn)` 里（音效、日志、回调宿主）。镜像宿主指针回写仍可用 `ui.Watch`。

## 指针桥

宿主仍传 `*bool`/`*int` 时，组件把指针镜像成信号。必须轮询时走 `kit.EveryTick`（带 `OnCleanup`）。新代码优先直接传 `*ui.Signal[T]`。弹层开合标志放宿主（如 `overlay.MenuState`），不要写在 `ui.Dynamic` 体内。

`overlay.BottomSheet` 是窗内自绘面板。手机上的系统 sheet 用 `mygo.PresentSheet`，那是窗口级 API，本库不包一层假组件。

## 图标与文案

- `icon`：唯一的 Lucide 入口，`Must` / `Filled` / `Names`，kebab 名。
- `brand`：彩色服务商 logo，`Has` / `Get` / `Lookup` / `Names`，svg 默认为空。
- `flag`：国旗与国家元数据，svg 默认为空。

语义到图标名见 [icons.md](icons.md)。

本库不调用 `T()` / `Tf()`。宿主传入已翻译字符串，可交互件必须有非空 label。icon-only 必须带无障碍名。高危动作不能只靠图标和颜色。

## 间距

`theme.Space(n)` 是长度的唯一来源。容器内衬用 `theme.Inset` 六档，一档一个数、四边相同：

`InsetBadge`(4) → `InsetChip`(8) → `InsetBar`(10) → `InsetRow`(12) → `InsetCard`(14) → `InsetSection`(22)，单位 DIP。

页面最外层横向留白用 `shell.Gutter()`（16 DIP）。设置页用 `form.SettingsPage`。

## 分层

只允许向下 import。类目包一文件一个导出组件，不收 `*ui.Context`。动效用 `motion`，场景装饰用 `fx`，宿主聚合用 `appkit`。包表见 [packages.md](packages.md)。

## 测试

无窗口优先：`ui.NewTester`。并行测若用 Tester 或信号，先 `ui.TakeTurn(t)`。细则见 [testing.md](testing.md)。

## 接入宿主

宿主 `go.mod` 加 `replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo`。主题在根视图
`theme.Apply` 一次（1.0 的视图只跑一次，主题档位变了要把子树重画），接 shell 的窗口把
`theme.For` 交给它的 `Theme` 钩子。
