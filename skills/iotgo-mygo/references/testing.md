# 测试

## 原则（沿用 AGENTS.md）

只为**真正会坏的行为**写测试。若被测代码改了而测试不会失败，或换个措辞测试就红，就别写。

**该测**：输入做了什么（点击、按键、拖拽、滚轮及其导致的状态）；不依赖视图的逻辑（解析、
格式化、队列、路由、指标计算、撤销栈）；刚修好的回归（在测试注释里写明曾经错在哪）；帧预算
（`perf_test.go` 里防空闲视图乱请求帧）。

**不该测**：某串标签有没有上屏（重复视图代码，改措辞即碎）；设置项默认值或表单行顺序；MyGo
本身（`AnimateTo`/弹簧会不会动）；依赖墙钟的时刻。

## 无窗口驱动：`uitest.Open`

本库测试一律不弹窗。公共助手住在 `uitest`（tier 1，只能被 `_test.go` import，这条由
`internal/archtest` 的 `checkImports` 守住；它不进生产构建，所以宿主仓也能用同一份收尾断言）：

```go
tt := uitest.Open(t, uitest.Padded(func() { … }), 500, 400)   // 收尾自动核四项报告
uitest.Click(t, tt, "保存")                                    // 按无障碍名或显示文字点
uitest.Rests(t, tt, "抽屉收起")                                // 两秒后画面必须是静的
before := uitest.Baseline(); … ; uitest.Cues(t, before, sound.CueSave)
```

- `Open` / `OpenAt`：在 `t.Cleanup` 里查 `Untracked` / `OwnedWrites` / `StaticEffects` / `StoreWrites`，
  并用 `ours()` 剔掉指向上游内核（`github.com/egoist/mygo`）的那几条——内核里的裸读改不动，
  本库自己的一条不放过。查在收尾而不是返回前：前两项记的是「装配那一轮读错地方」，
  后两项要等测试真点了拖了才有料。
- `OpenAt(t, now, …)` 用来钉时钟起点：相位取自 `ui.Current().Now` 的动画与文本，零值时与
  `NewTester` 一致，golden 比对就要给个固定 `now`。
- `Find` 找不到直接 `Fatalf` 并把屏上文字全列出来——拿零矩形再 `ClickAt(0,0)` 会点到左上角
  那颗，功能坏了测试还是绿的。
- `Settles` 与 `Rests` 不是一回事：`uitest.Settles` **先要看到此刻确有东西在动**（静了报
  "no animation"），再等它停下。各包 `helpers_test.go` 里那座小写的 `settles` 早退于
  「没有帧在等」，因此照不了宿主直接写字段的场景——那几个包自备了 `hostTick`
  （`Advance(200ms)` + `Frame`），因为镜像桥每 16ms 读一回指针，而宿主改字段不打招呼。

## 各包自带的 `helpers_test.go`

迁移是分包推进的（189 个文件已走 `uitest.Open`，其余仍用 `ui.NewTester` + 本包助手），
所以两种写法都能在仓里读到：

```go
func render(view func())                         // ui.Render(view, 500, 400, 1)，跑一帧不截图
func padded(view func()) func()                  // 包一层 Column 供多件同屏
func find/click(t, tt, "无障碍label")            // 对应 uitest.Find / uitest.Click
func settles(t, tt, "what")                      // 见上面那条区别
func quiet(t, tt)                                // 手写的四项报告断言，uitest.Open 已自带
```

UI 交互测试的套路：建视图 → 以**无障碍 label** `Find`/`Click`/`Key` → 断言组件写回的指针
状态（`*int`/`*bool`/`*string`）。音效用 `baseline()`/`cues()` 断言发了哪些 cue；像素只在需要
覆盖时看（`at(tt, x, y, color)`、`moves(tt, d)`），不逐像素断言。

**MyGo beta.15 带来的两处 `Tester` 口径变化**（不是签名破坏，却让原本绿着的断言改口）：

1. `Texts()` 现在把输入框里的内容也算一条文本——靠 `HasText("Apple")` 断「下拉已收起」会恒真，
   因为选中那条建议正躺在框里；改成按名字点一下，点不到才算列表真没了。
2. `Tester.Now` 统一了测试时钟——相位取时钟的入场从信号落下那一刻就走，第一帧画出来时
   已经过了起点；断言因此从「精确等于背景色」改成「还没到终点色」。

## 纯逻辑优先

算术 / 解析 / 状态机放 tier-1 纯函数包，直接写表驱动测试，最省也最稳：`series`（MA/MACD/
BOLL/KDJ）、`ansi`（SGR 转义解析）、`flow`（相机、贝塞尔、撤销栈）、`diagram` 的 `FlowGraph`
模型层都这么测。视图层（NodeEditor 等）按 AGENTS.md 不为"标签上屏"写断言，只做人工目视核对。

## 提交前

从模块目录（一条命令走完闸门链）：

```sh
make check    # build + test + fmt-check + gen-check + vet
```

手工分步就是：

```sh
gofmt -l .
go vet ./...
go test ./internal/...      # archtest：分层、签名、注释每行≤15词、文件<500行
go test ./...
go build ./...
```

改了导出件还要 `make gen` 重生成 `docs/api` 与 demo 的 catalog/registry，`make gen-check`
会卡住忘了这一步的提交。新增或改动的 UI 测试用 `-count=5` 跑一遍，偶发就修或删，不要
重试放行。archtest 的注释规则对 `_test.go` 同样生效：每条 `//` 行不超过 15 词，文档注释可
换多行这样写，但不许用 `/* */` 块注释（`//go:` 指令行除外）。慢的全量 race 交给用户，
别在迭代里反复跑。
