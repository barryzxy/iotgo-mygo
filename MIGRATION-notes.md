# mygox-ui 移植注意清单（P0c 试迁结论，P1-P4 逐件遵循）

来源：`.tmp/mygox-ui-main`（github.com/margbug01/mygox-ui，MIT，mygo v0.10.0）
向本库（mygo v0.11.1）迁移的适配结论。试迁件 `fx.GlowEffect` 已端到端验证本清单。

## API 差异（v0.10.0 → v0.11.1）

无破坏性差异。mygox 用到的 `c.Theme()`、`ui.Element` 事件、`AnimateTo`、
`RadialGradient`/`FillRadialGradient`、`ZIndex(int)`、`ui.Hex(string)`、
`PassThrough()`、`LinearGradient{From,To,Angle,Start,End,Oklab,Stops}`、
`ConicGradient{Stops,Center,Angle,Oklab}`、`Color.Mix(other,t)`、`Color.Alpha(f)`、
`PointerPosition()` 在 v0.11.1 全部存在、语义一致，可直接映射。

## 必须改写项（每件固定五处）

1. **变参改必填**：mygox 全是 `X(c, opts ...XOptions)`；本库 archtest 禁止分类包
   （tier 2-5）导出组件带变参。统一改为 `X(c *ui.Context, o XOptions, content func())`，
   Options 位于最后（或倒数第二、后跟具名 `content func()`），零值即默认值。
2. **颜色走主题 token**：mygox 硬编码 hex 默认色（如 `ui.Hex("#6366f1")`）一律换成
   本库语义来源（fx 包用 `palette(t)` 四信号色；分类包用 `c.Theme()` 的
   Surface/Border/文本色），Options.Colors 为空时回退主题。
3. **动画 helper 对齐**：mygox 每文件自带 `phaseSeconds/lerp32/clamp32/mod1` 私有副本；
   迁入 fx 用现成 `phase(c,e,period)`/`fract`/`unit`；迁入分类包则按 hotkey 先例自带
   小 helper（小写、不导出，不受一文件一组件约束）。`ReduceMotion` 下 `phase` 返回 0
   且不请求帧，沿用。
4. **静帧不空转**：凡是 "static/off" 模式分支，不得调用会置 `e.Loop` 的动画函数——
   `ui.NewTester` 的 `FramePending()` 测试会抓（GlowEffect 试迁即在此修过一次）。
5. **生命周期红线**（diagram 崩溃回归的教训）：输入回调内只改 `ui.Local`/指针 +
   return true；禁存 `ui.Element` 跨帧、禁回调内 `SetChanged()`/`Shortcut()`；
   键盘读 `ev.Kind/Key/Mods`。每个新交互件配一条 `ui.NewTester` 存活/回归测试，
   新 UI 测试本地跑 `-count=5`。

## 命名与落位

- 一文件一组件、文件名 snake(组件名)、Options 名 = 组件名+Options（archtest 强制）。
- 与分类包撞名（Button/Alert/Dialog…）的 mygox 件不新迁，按 `.tmp` 对照清单
  决策 1/2 合并进本库现有件。
- `components` 门面为可选：仅当需要聚合展示时加类型别名 + 委托函数。
- 新包才动 `internal/archtest/rules_test.go` tiers 登记；现有包（fx/motion/diagram/…）不用。

## 每件管线（照抄即对）

写件 → 包内 `_test.go`（纯逻辑 + Tester）→ `gofmt -l` / `go vet` / `go build ./...` →
`go test ./internal/archtest -count=1` → demogen 重生成
（`go run ./tools/demogen -registry examples/demo/registry_gen.go -catalog examples/demo/catalog.txt`）→
`examples/demo/cn_names.go` 补中文名 → `go test ./examples/demo/ -count=1`（demo 存活）→
分块中文提交。seeder 造不出的新参数类型在 `examples/demo/seedtext.go` 补 `str/number/real` 规则。

## 已知坑

- `MaxWidthPercent` 类 API 传的是百分数不是 0-1。
- PowerShell 下多管道 `Select-String` 输出会被终端截断，批量扫描用 Grep 工具或落盘脚本。
- demogen 不带 `-registry`/`-catalog` flag 会直接报错。
