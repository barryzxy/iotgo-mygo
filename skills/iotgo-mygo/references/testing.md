# 测试

## 原则（沿用 AGENTS.md）

只为**真正会坏的行为**写测试。若被测代码改了而测试不会失败，或换个措辞测试就红，就别写。

**该测**：输入做了什么（点击、按键、拖拽、滚轮及其导致的状态）；不依赖视图的逻辑（解析、
格式化、队列、路由、指标计算、撤销栈）；刚修好的回归（在测试注释里写明曾经错在哪）；帧预算
（`perf_test.go` 里防空闲视图乱请求帧）。

**不该测**：某串标签有没有上屏（重复视图代码，改措辞即碎）；设置项默认值或表单行顺序；MyGo
本身（`AnimateTo`/弹簧会不会动）；依赖墙钟的时刻。

## 无窗口驱动

本库测试一律不弹窗。每个包自带 `helpers_test.go`，提供固定小工具：

```go
func render(view func(c *ui.Context))            // ui.Render(view, 500, 400, 1)，跑一帧不截图
func padded(view func(c *ui.Context)) func(c *ui.Context)  // 包一层 Column 供多件同屏
tt := ui.NewTester(padded(func(c *ui.Context){ … }), 500, 400)
find/click(t, tt, "无障碍label")                 // 按 label 找元素、点击、补一帧
settles(t, tt, "what")                            // Advance 2s 后断言 FramePending 已停
```

UI 交互测试的套路：用 `ui.NewTester` 建视图 → 以**无障碍 label** `tt.Find`/`tt.Click`/`tt.Key`
→ 断言组件写回的指针状态（`*int`/`*bool`/`*string`）。音效用 `baseline()`/`cues()` 断言发了哪些
cue；像素只在需要覆盖时看（`at(tt, x, y, color)`、`moves(tt, d)`），不逐像素断言。

## 纯逻辑优先

算术 / 解析 / 状态机放 tier-1 纯函数包，直接写表驱动测试，最省也最稳：`series`（MA/MACD/
BOLL/KDJ）、`ansi`（SGR 转义解析）、`flow`（相机、贝塞尔、撤销栈）、`diagram` 的 `FlowGraph`
模型层都这么测。视图层（NodeEditor 等）按 AGENTS.md 不为"标签上屏"写断言，只做人工目视核对。

## 提交前

从模块目录：

```sh
gofmt -l .
go vet ./...
go test ./internal/...      # archtest：分层、签名、注释每行≤15词、文件<500行
go test ./...
go build ./...
```

新增或改动的 UI 测试用 `-count=5` 跑一遍，偶发就修或删，不要重试放行。archtest 的注释规则对
`_test.go` 同样生效：每条 `//` 行不超过 15 词，文档注释可换多行这样写，但不许用 `/* */` 块注释
（`//go:` 指令行除外）。慢的全量 race 交给用户，别在迭代里反复跑。
