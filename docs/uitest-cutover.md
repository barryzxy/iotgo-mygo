# uitest.Open 转化实测（分档、根因、已落地范围）

`uitest.Open` 已经公开（见 `uitest/uitest.go` 与 CHANGELOG），它相对 `ui.NewTester` 只多两件事：
收尾查 **Untracked / OwnedWrites / StaticEffects / StoreWrites** 四项报告，以及自动 `Close()`。
本文回答的是**全库换过去要付多少代价**——不是「该不该换」。结论先放这儿：

- 全库 50 包 2602 个站点，换完**净新增红 302 个测试**（HEAD 基线只有 `examples/demo` 的
  `TestAutoRenderIsQuiet` 一条既有红）。
- 302 红**不是均匀摊开的**：21 个包一个都不红（989 站点，已全部落地），3 个包独占 113 红。
- 红集中在两类根因上，其中一类（Untracked 的大头）卡在 MyGo 内部，本仓改不动。
- 本文只出报告：**不改库的契约，不改四项的口径**。A 档已经落地并单独提交，B/C/D 等
  StaticEffects 口径定完再说。

## 怎么测的

一条链路，四步。脚本写在本机 `.tmp/uitestaudit/` 下（点开头目录，`go` 不做包扫描），**这批现场
目录事后已整体清空、不入库**，所以下面是当时跑的命令形状，重跑得照本节留下的判据重写：

```powershell
# 1) 全库机械改写到工作树（先看清单再加 -apply；-pkg 按相对目录精确匹配）
go run ./.tmp/uitestaudit -repo . -apply ; go run ./.tmp/uitestaudit -repo . -fiximports
# 2) 转完直接跑测试，用 -json 取归属（非 -v 的文本流会把 --- FAIL 明细打在 FAIL <包> 之前）
go test -json ./... -count=1 > .tmp/uitestaudit/full.json
# 3) 解析成「每包红几条、各报中几项、命中帧住在谁的源码里」
go run ./.tmp/uitestaudit/parse .tmp/uitestaudit/full.json
# 4) 与 HEAD 基线（同样的 2、3 步跑在未改写的树上）相减，得净新增红
```

改写器只用 `go/ast` + `go/parser` + `go/token`，零第三方依赖。为什么非走 AST：站点分散在
551 个测试文件里，`ui.NewTester` 的实参横跨闭包、变量、换行，按行匹配的正则既认不出
`NewTesterWith` 也数不清哪个位置能塞进 `t`。

有一处**必须单独走一遍**：`addImport` 是把新 spec 插在 import 块首位的，于是 uitest 落进了
`"math"`、`"os"`、`"testing"` 那一组。gofmt 只在组内排序、**从不跨组移动**，所以
`gofmt -l` 空白完全不代表分组是对的——这一点值得单独记住，它不是 gofmt 的 bug，是它的分工。
修它的是一个单独跑的小工具 `impfix`（同样随 `.tmp/` 清掉了；判据：spec 所在组里还有没有别的
模块路径，首段含点号即非标准库）。

## 结论一览

| 问题 | 实测答复 |
| --- | --- |
| 站点多少 | 2602 处 / 50 包，散在 551 个受版本管理的 `_test.go` 里 |
| 能机械换吗 | 2550 处可以直接换；8 处卡在「助手拿不到 `t`」；44 处是 `ui.NewTesterWith`（要换 `OpenAt`） |
| 换完红多少 | 303 个失败测试，其中 **302 因四项报告**，另 1 个是 HEAD 上就红的 |
| 红怎么摊 | 21 包 0 红（A 档）；15 包各红 ≤5（B）；11 包中量（C）；3 包独占 113（D） |
| 站点多就红多吗 | **不**。`project` 130 站点 0 红、`motion` 106 站点 0 红；`notebook` 57 站点红 56 |
| 四项里谁最凶 | StaticEffects 284 行、Untracked 101 行、OwnedWrites 68 行、StoreWrites 0 行 |
| 责任在谁 | Untracked 的本仓帧 76 / MyGo 帧 176；OwnedWrites 本仓 210 / MyGo 0；StaticEffects 本仓 1211 / MyGo 16 |
| 已落地 | A 档 21 包 989 站点，173 个文件，3 个提交 |

## 分档

| 档 | 判据 | 包 | 站点 | 红测试 | 状态 |
| --- | --- | --- | --- | --- | --- |
| A | 换完零红 | appkit、button、chart、choice、color、dashboard、data、diagram、flow、fx、hotkey、layout、mail、motion、navigation、overlay、project、shell、smithchart、software、typography | 989 | 0 | **已落地** |
| B | 红 ≤5 且命中帧全本仓 | tmaitools 94/5、learn 28/4、schedule 84/4、chat 69/3、code 77/3、content 33/3、form 56/2、geo 22/2、home 33/2、input 115/2、kit 20/2、marketing 54/2、media 52/2、datetime 59/1、desktop 32/1 | 828 | 38 | 未动 |
| C | 中量且同一根因 | shop 89/19、agent 54/18、files 70/18、game 44/18、display 68/17、devtools 53/14、feedback 51/13、account 85/12、theme 15/9、social 76/8、health 29/6 | 634 | 152 | 未动，等口径 |
| D | 卡上游或特例 | notebook 57/56、finance 89/46、examples/demo 5/11 | 151 | 113 | 未动 |

989 + 828 + 634 + 151 = 2602；0 + 38 + 152 + 113 = 303。

`kit` 只有 20 站点却排进 B 而非 A，是因为它有 2 条 Untracked 红（本仓帧 5）——A 档的门槛是
**零红**，不是「红得少」。这条门槛是故意设硬的：换一批就该这批全绿，混着红进提交就分不清
是转化带进来的还是本来就有。

## 根因一：StaticEffects 几乎全是动画件（284 行，占命中大头）

MyGo 在 `ui/tester.go` 里给这一项写的判据是「Watch/Effect 首轮没读到任何信号，故永不重跑」。
按热点行读下来，本仓命中的地方**清一色是 `ui.AnimateTo` / `ui.AnimateColorTo` / `ui.Keyframes`**：
源值是一个常量 getter，读不到信号，于是那个动画被报成「静态的、永不重跑的 effect」。

这里有两件事，不能混成一件：

**(a) 语义正确，但报告为真。** 进度条入场那一段就是这个形状——
`finance/savings_goal.go:51` 的 `ui.AnimateTo(func() float32 { return float32(share) }, ui.Smooth)`，
它上面那行注释写得明明白白：「比例装配时就定了，动画只是入场那一段」。动画**本来就不打算**
因信号变化而重跑，它只负责从 0 走到 share。报告说的是事实，代码也没错，**是口径与意图冲突**。

**(b) 真冗余。** 颜色那一支不少属于此类：`finance/helpers.go:90` 的 `tintTile` 给
`ui.AnimateColorTo` 喂 `func() style.Color { return ink().Alpha(0.12) }`，而经 `tile()` 进来的那条路
（`helpers.go:81`）传的是常量 `ink`——颜色恒定的方块套了一个补间，永不生效，删掉补间直接取色即可。

所以 C 档不能闷头改：**先定口径**——「首轮无信号的动画件」到底算不算债？
- 若算（严格）：那 284 行都得改成 `ui.Static`/直接取值，入场动画要么换成 `Keyframes` 的显式一次性
  播放，要么给信号加一个假的启动 tick。改动面横跨 11 包。
- 若不算（放行）：`uitest.Open` 需要一条豁免（按调用点或按件），否则这道闸门在 C 档永远是红的，
  而红久了就没人看了。

这个决定**不属于本文**，本文只把代价量出来。

## 根因二：Untracked 的大头住在 MyGo 里（101 行，本仓帧仅 76）

帧归属一列把责任划清了：Untracked 命中的栈帧里 **MyGo 内部 176 帧 vs 本仓 76 帧**。
`notebook` 一包独占 MyGo 帧 159——几乎全部指向 `ui/editor/mount.go:218`，那是
`func (ed *editor) track()` 里的 `ed.changes.Get()`。**本仓改不动它**，notebook 那 56 条红
要么等上游，要么在这一包上把 Untracked 降级。这正是 notebook 被单列进 D 档的原因。

本仓自己那 76 帧是可以直接修的，而且修一处就说明口径是对的。A 档里唯一一条真红就是这个形状：
`appkit/faces_test.go` 的 `facesRow` 视图里先 `*c.Theme()` 读一次、紧接着 `SetTheme` 把同一信号换掉——
那次读建不成依赖，报 Untracked 完全正确，改成 `ui.Untrack(c.Theme)` 即绿（对照：`choice` 的
`heightWith` 也调 `SetTheme`，但它不先读，所以不红）。这条修复在提交 `99f23ca2` 里单独说明。

## StoreWrites 报 0 是「没覆盖」，不是「干净」

四项里 StoreWrites 一行都没命中，容易被读成「本仓 store 用法全对」。不是。
全库搜 `ui.NewStore` / `reactive.NewStore`，**只有 `uitest/uitest_test.go:62` 一处**（那是这项自己的
测试）。`notebook` 里的 `notes.Store` 是本仓自定义类型，不是 MyGo 的 store，四项报告看不见它。

也就是说：这一项在现存测试上**没有覆盖面**。写文档、写评审结论时都不能拿「0 命中」当成绩。

## 本次落地的 A 档

21 包 989 站点全清，173 个 `_test.go`，分三个提交（性质不同才分开，不是为了凑数）：

| 提交 | 内容 | 文件 |
| --- | --- | --- |
| `dfb5f6c1` | 纯机械替换的 14 包 | 102 |
| `03ffaee4` | 助手签名收 `t` 的 6 包（`heightWith`/`looks`/`appears`/`show`/`chartTester`+`snapAt`/`still`） | 66 |
| `99f23ca2` | appkit，含上面那条 Untracked 真修 | 5 |

989 = 981 处机械改 + 7 处经助手 + 1 处 `NewTesterWith`→`OpenAt`；落地后实测
`uitest.Open(` 988 + `uitest.OpenAt(` 1 = 989，与账面一致。剩余 `ui.NewTester(` 1570 +
`ui.NewTesterWith(` 43 = 1613 = B 828 + C 634 + D 151。

复验口径（都是当场跑过的，不是推断）：`gofmt -l` 对 21 包为空；`go vet` 无输出；
`go test -count=1` 21 包全绿；手改的 7 包再跑 `-count=5` 全绿；全库 `go test ./...` 只剩
`examples/demo` 那条既有红。BOM 与 CRLF 逐文件按字节数过，均为 0。

（那条红与转化无关，事后已单独修掉：`ours` 只拿绝对目录比前缀，而本机 `GOFLAGS=-trimpath`
下 `runtime.Caller` 报的是模块相对路径，两条断言因此从不命中——登记在 CHANGELOG
「测试与守卫」。修完全库 `go test ./...` 零红。）

批量补 `t` 的正则是 `(?<!func )\bchartTester\(` 这一型——**只匹配调用点，不碰签名**；写盘一律
`[System.IO.File]::WriteAllText` 配无 BOM 的 `UTF8Encoding`。PowerShell 的 `Set-Content -Encoding utf8`
会写成 BOM+CRLF，管道进 `Out-File` 还会把 go 输出里的 `ok` 变成 `?`，这两条坑都踩过才定下的写法。

## 已知例外与遗留

- **`smithchart/export.go:104` 不换**，且这是对的：它在生产代码里无头渲染图片，
  `uitest.Open` 要的是 `testing.TB`，接不上。审计只扫 `_test.go`，所以这条不在 2602 里。
- **`project/helpers_test.go:18` 的注释仍写 `ui.NewTester`**。它是本次之前的措辞，那文件没进
  本次 diff；`testerNow()` 实际是被测试拿来造夹具日期的，说它是「NewTester 起步所用的那只时钟」
  本来就不准。改它得另开一次，不混在转化提交里悄悄动。
- **助手计数别用 `git grep -c`**：`-c` 是每文件一行，配 `Measure-Object -Line` 数出来是**文件数**。
  本次差点按「chartTester 8 处」去手改，实际是 42 处 / 8 文件（`git grep -o` 才对）。
- **`stash@{0}` 是转化之前存的全库改动**，与已提交的 A 档重叠，**不能再 `git stash pop`**。
  要接 B/C/D 就按上面的链路重跑一遍，确认无残留后 `git stash drop`。
