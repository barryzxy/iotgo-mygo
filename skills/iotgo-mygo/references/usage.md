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
- 主题由壳每帧安装（接 `shell` 的交给它的 `Theme` 钩子，自己开窗的在根视图 `theme.Apply` 一次）。组件内不 `SetTheme`。取色与读表见下面「外壳与主题」。
- 装配与绑定在 UI 线程。装配里不启动后台 I/O。goroutine 里改 UI 用事先拿到的 `c.Post`。
- 一次性反馈只写在 `kit.WhenMoved(get, fn)` 里（音效、日志、回调宿主）。**不要**在 `ui.Watch` 的 apply 直接体内出声：`Watch` 登记那一趟就跑一次 apply、且 `prev` 是零值，整页重装会每轮补一声。镜像宿主指针回写仍可用 `ui.Watch`。

## 指针桥

宿主仍传 `*bool`/`*int` 时，组件把指针镜像成信号。库内只有一座通用版 `kit.MirrorPtr(ptr)`（轮询把宿主的写接进信号，信号变了再写回）；对着一个现问的读函数、不回写宿主的那一座是 `kit.Mirror(get)`。新包别再手抄一份；切片与映射因为 `comparable` 约不住，留在各包自己那座，理由写在各站注释里。必须轮询时走 `kit.EveryTick`（带 `OnCleanup`），不拿 `ui.OnFrame` 做轮询——值相等就 `return false` 会让桥首帧即停，不等就每帧索要白占帧预算。新代码优先直接传 `*ui.Signal[T]`。弹层开合标志放宿主（如 `overlay.MenuState`），不要写在 `ui.Dynamic` 体内。

`overlay.BottomSheet` 是窗内自绘面板。手机上的系统 sheet 用 `mygo.PresentSheet`，那是窗口级 API，本库不包一层假组件。

## 图标与文案

- `icon`：唯一的 Lucide 入口，`Must` / `Filled` / `Names`，kebab 名。名字不在库里是**装配期 panic**。
- `brand`：彩色服务商 logo，`Has` / `Get` / `Lookup` / `Names` + 种子变量 `Known`，svg 默认为空。
- `flag`：国旗与国家元数据，`Get` / `Has` / `Lookup` / `CodeByName` / `Names` / `Gallery` + 名单变量 `Countries`，svg 默认为空。

语义到图标名见 [icons.md](icons.md)。

本库不调用 `T()` / `Tf()`。宿主传入已翻译字符串，可交互件必须有非空 label。icon-only 必须带无障碍名。高危动作不能只靠图标和颜色。

## 间距

`theme.Space(n)` 是长度的唯一来源。容器内衬用 `theme.Inset` 六档，一档一个数、四边相同（
下表是默认密度、`Space`=4 时解出的 DIP，换密度会跟着收放）：

`InsetBadge`(4) → `InsetChip`(6) → `InsetBar`(8) → `InsetRow`(10) → `InsetCard`(14) → `InsetSection`(22)。

写法是展开：`.Style(s.Padding(theme.InsetCard.Pad()))`。**`Pad()` 不收参数**——密度与字号从
当前那一帧的 Theme 里读，所以只能在绘制轮里调，不能存成 const。控件（`button.*`、`input.*`、
`appkit.Choose*`）自己的 padding 归「工具条脸等高」契约管，宿主不得换成档位。单侧留白写
`s.Pad(top, right, bottom, left)`，那个 0 是版式决定，不是档位。

页面最外层横向留白用 `shell.Gutter()`（16 DIP）。设置页用 `form.SettingsPage`：宽控件（路径、
输入框、色块行）传 `Stacked: true`，不用 `Width(260)` 包一层列伪装竖排。

## 外壳与主题

只有两种壳：`shell.NewSidebar(shell.SidebarOptions{…})` 与 `shell.NewWindow(shell.WindowOptions{…})`，
都返回 `*Frame`（没有 `shell.Frame(...)` 这种构造函数）。内容顶部由壳垫——plain 窗、侧栏壳、
`SetPage` 覆盖页三种都是同一个规矩，宿主别再按 `shell.Header()` 自己补一段，否则白空出两倍头部高。
头部右端那一排控件走 `SidebarOptions.HeaderActions`；要把整页顶到窗最上，开 `ContentBehindHeader`。

主题由壳每帧安装，视图里绝不 `SetTheme`。`theme.Use` 只发布一张表、不发信号，宿主得推主题函数
读的那格代号（密度、强调色那一格），壳才会重装配、`theme.Space` 与 `Inset.Pad` 才按档收放；
不用 shell 的宿主需自己把换主题记成一个代号。颜色用 `s.Palette` / `ui.Untrack(c.Theme)`，
构造颜色用 `s.RGB` / `s.Hex`——对 `s.Palette` 的符号色做 `Mix`/`Over` 混出来是黑的（通道全零）。

## 分层

只允许向下 import。类目包一文件一个导出组件，不收 `*ui.Context`。动效用 `motion`，场景装饰用 `fx`，宿主聚合用 `appkit`。包表见 [packages.md](packages.md)。

`internal/archtest` 的四条 1.0 守卫（轮询读法、已删 API、默默画错、Watch 里出声）就是上面
几条红线的机器版，名单与逐条含义见 [packages.md](packages.md) 的「1.0 专属守卫」。

## 测试

无窗口优先：`uitest.Open(t, view, w, h)`（收尾自动核四项反应性报告）。并行测若用 Tester 或信号，先 `ui.TakeTurn(t)`。细则见 [testing.md](testing.md)。

## 接入宿主

宿主 `go.mod` 加 `replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo`。主题在根视图
`theme.Apply` 一次（1.0 的视图只跑一次，主题档位变了要把子树重画），接 shell 的窗口把
`theme.For` 交给它的 `Theme` 钩子。
