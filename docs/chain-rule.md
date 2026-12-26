# 控件返回值上链式改轴（chain 规则可行性评估）

基线：各宿主仓 `.qoder/rules/mygo.md` 里那条「危险信号」——「`appButton`/`busyButton`/
`labeledIconButton`/`appIconButton` 这类控件件的返回值上出现 `s.Grow(`」，并附一条
`Get-ChildItem internal/app/*.go | Select-String 'Btn.*s\.Grow\(|s\.Grow.*Btn'` 的巡检命令。
本文回答的是**这条口径能不能做成机械闸**。结论：**按它现在这句口径不能**——真能机械判的那一型
（脸在纵列里抢高度）在 16 仓存量 0 处，只配当回归护栏；而那条巡检命令现在就是空转的。
只出报告——不改库的契约，不改任何仓的规则文本。

## 怎么测的

一次性 AST 巡检（`go/ast` 解析，只读、不落任何仓的文件），走两遍：

- **库侧**：`iotgo-mygo` 里返回 `ui.Element` 的导出顶层函数，逐个看它有没有在自己的返回值上
  链摆放属性（`Width`/`Height`/`Grow`/`AlignSelf`/`NoShrink`/`Shrink`/`Min*`/`Max*`）。
- **宿主侧**：16 个 `tmai-iotgo-*` 仓的 `internal/**/*.go`（3286 个文件），把每一处
  `<表达式>.Style(...)` 的链**归约到最初那次调用**——中间的 `.Key()`/`.Label()`/`.OnClick()`
  以及连写的第二个 `.Style()` 都不算「被链的那件」——再按被链的是哪件分档。

归约不是讲究：115 处按钮脸属性命中里只有 67 处是 `X(...).Style(...)` 直接挨着的，其余 48 处隔着
1~3 层调用（1 层 41、2 层 5、3 层以上 2），**按行匹配的正则看不见它们**（见下文「巡检命令为什么
命中 0」）。命中之后再沿父链往上找最近的 `ui.Row`/`ui.Column` 定轴向：只穿 `.Children(func(){…})`
（那是版式本身），同函数内 `row := ui.Row()` 之后 `row.Children(...)` 那一型也认回容器；把元素
交给 helper 的闭包一律判「不知道」，因为祖先不是父（详见「父容器才是判据」）。

得先说清一份代价：程序里那张「哪些件有脸契约」的表（`faceControls` 46 个、`containers` 30 个，
`fieldFaces` 那 7 个是前者的子集）是本文**手写**的——这恰恰就是下文要说的问题：库里没有这张表，
谁要做闸都得先凭人工判断写七八十个名字，写完还得跟着库维护。

## 结论一览

| 问题 | 实测答复 |
| --- | --- |
| 库侧有现成的「控件脸」名单可读吗 | 没有。753 个返回 `ui.Element` 的导出件混着容器件、文本件与控件件，228 个一个摆放属性都没自报；唯一的脸清单是 `appkit/faces_test.go` 里画在同一行的那 6 张脸，写在测试代码里而不是可导出的数据 |
| 宿主违规多少 | 收 833 处：718 处落在字段脸（`input.TextInput` 623、`input.TextArea` 76、`numberBox` 17、`input.NumberInput` 2），115 处落在按钮/下拉/页签脸 |
| 那 115 处是违规吗 | 99 处链的是 `Shrink(0)`/`NoShrink(true)`——正是同一条规则文件自己建议的写法；剩下 11 处属性命中（9 个站点；`Grow` 6、`Width` 5、`Height` 0）逐条读过，**0 处是把脸压瘪的 bug** |
| 规则里那条巡检命令能用吗 | 命中 0 行 |
| 按父容器分轴之后还剩几处真违规 | 按钮脸在 `ui.Column` 里链 `Grow`/`Height`（即规则警告的「把脸压瘪」）：**0 处** |
| 立闸还缺什么 | 缺「这一行里除了这颗脸还有没有别的控件」这一判据；它只在字面 `Children` 块内可判，交给 helper 就判不了（这类站点占 608 处的 16%，加上走到声明头的共 32%） |

## 库侧事实：名单不存在

返回 `ui.Element` 的导出件 753 个，各自在返回值上自报的摆放属性（一件自报多个属性则各计一次）：

| 自报的属性 | 件数 | 自报的属性 | 件数 |
| --- | --- | --- | --- |
| `Width` | 474 | `MinWidth` | 20 |
| `Height` | 288 | `MaxWidth` | 11 |
| `AlignSelf` | 127 | `MinHeight` | 9 |
| `Grow` | 125 | `MaxHeight` | 3 |
| `NoShrink` | 70 | `Shrink` | 1 |

「脸归契约管」在库里目前只落地为两样东西：`appkit/faces_test.go`（把 `input.TextInput`、
`input.IntegerField`、`appkit.ChooseFixed`、`button.Button`、`button.IconButton` 与 Dense 变体
画进同一行断言同高，另两条密度线只测前三张）与各处源码注释。**没有任何可导出的名单**说
「这 N 个件有脸契约」。753 件里谁是脸，AST 答不出来：容器件同样返回 `ui.Element`、同样自报
`Width`（`layout.ScrollArea` 自己就报 `Grow`/`Width`）。任何以「扫库自动生成名单」为起点的闸，
第一版就会把 `layout.ScrollArea`、`typography.Text`、`data.Table` 收进控件名单。

## 宿主侧事实：833 → 115 → 11 → 0

按仓（链在控件名单上的轴属性站点数）：`atcmd` 104、`mqtt` 102、`lua` 92、`serial` 69、`issh` 65、
`network` 57、`modbus` 55、`bridge` 51、`mygo` 41、`tpm` 37、`ipscan` 33、`modsim` 33、`float` 31、
`tswg` 28、`mqttbroker` 18、`caddy` 17。

**第一刀：字段脸不是按钮脸。** 718 处链在 `input.TextInput`/`input.TextArea`/`numberBox`/
`input.NumberInput` 上，构成为 `Width` 268、`Grow` 158、`MinWidth` 146、`NoShrink` 96、`Shrink` 26、
`Height` 15、`MinHeight` 9——字段的宽度**就是内容本身**，
一行里让它吃剩余宽度（`Grow(1)` + `MinWidth(0)`）是各仓规则承认的写法；规则另外只禁「设置页/表单里
给 `input.TextInput` 写死宽度」那一种语境，而那要看父容器在不在 `form.SettingsPage` 的内容区里，
不是一句「件名 + 属性名」能答的。把它和按钮脸算同一档，闸一开就红 718 处。

**第二刀：按钮脸上的 115 处有 99 处是 `Shrink`/`NoShrink`**（`Shrink` 58、`NoShrink` 41、
`MinWidth` 5），而这些恰恰是规则正文里写给宿主的建议——「工具条/密集行里的按钮用 `appButton`
并 `.Style(s.Shrink(0))`」。同一条规则一边建议一边当作危险信号，闸无法同时满足。

**第三刀：剩下 11 处属性命中（9 个站点，两处同时链了 `Grow` 与 `Width`）逐条判定。** 「父」一列是
巡检沿父链走出来的实测值，不是目测；`unknown` 表示走到了声明头、本函数里看不到容器。

| 站点 | 链了什么 | 父容器（实测） | 判定 |
| --- | --- | --- | --- |
| `atcmd/internal/app/ui_at_debug.go:692` | `appButton` 链 `Width(110)` | `ui.Row`，与两颗定宽 `TextInput`（84/46）+ `chooseFixed(70)` 同排 | 合法：密集指令行里的定宽槽位 |
| `atcmd/internal/app/ui_at_modeconfig.go:230` | `appButton` 链 `Width(220)` | `ui.Row`（`row := ui.Row()` 之后 `row.Children(...)`） | 合法：三列表格那一列的定宽槽，不是表单末端主按钮 |
| `float/internal/app/floatpanel.go:280` | `segmentedWrap` 链 `Width(Fill)` | `ui.Column` | 合法：交叉轴铺满，正是规则说的正解 |
| `issh/internal/app/term_complete.go:742` | `appButton` 链 `Grow(1)` | `ui.Row`，一行只有这颗候选按钮 | 有意：按钮即该行内容 |
| `lua/internal/app/ui_lua_sim.go:142` | `chooseSearch` 链 `Grow(1)` + `Width(Fill)` | `unknown`：站点住在 `simPortField()` 体内，收走它的那颗 `ui.Row` 在调用方（`ui_lua_sim.go:110`） | 有意：字段本体吃剩余宽度 |
| `lua/internal/app/ui_lua_studio.go:301` | `chooseSearch` 链 `Grow(1)` + `Width(Fill)` | `ui.Row`（`portField()` 自己在 `ui_lua_studio.go:291` 建的） | 同上 |
| `modbus/internal/app/ui_modbus_write.go:224` | `button.Button` 链 `Grow(1)` | `ui.Row`（预设命令一行一颗），按钮内部再建 `ui.Column` 放名称与数据 | 有意：这是内容块，不是工具条脸 |
| `serial/internal/app/ui_serial_testcase.go:554` | `appButton` 链 `Grow(1)` | `ui.Row`，用例列表一行一颗 | 有意：按钮即该行 |
| `lua/internal/app/ui_serial_testcase.go:554` | `appButton` 链 `Grow(1)` | 同上：同一面板在两仓各存一份 | 同上 |

也就是说：这条规则**作为人工评审口径是有效的**（它提醒评审去看「调用点替控件挑了主轴」），
但它圈出的 11 处全是刻意的内容块/定宽槽，机器判不出「刻意」二字。

## 父容器才是判据

规则原文自己给了判据：「判据只有父的轴向这一个」。把 608 个链式站点（833 个属性命中）按
最近的父容器分完：

| 最近的父容器 | 站点 | 这一档里 `Grow` 吃什么 |
| --- | --- | --- |
| `ui.Row` | 209 | 宽度——多数合法 |
| `ui.Column` | 203 | 高度——就是规则警告的「把脸压瘪」那一型 |
| 交给 helper 转出 | 95 | 看不清：真父在调用点 |
| 走到声明头 | 101 | 看不清：整颗件由本函数之外的容器收走 |

第一版只认字面链式写法，把 `row := ui.Row()` 之后再 `row.Children(...)` 那一型误判成「看不清」——
`atcmd/internal/app/ui_at_modeconfig.go:224` 就是这样，明明在 Row 里却被记成了 helper。补上同
函数内的容器赋值解析之后，`ui.Row` 涨 2、`ui.Column` 涨 9，「看不清」从 34% 降到 32%；按钮脸
那一档不受影响（本来就是 0 处）。这一段留着是因为它正好说明：**这类巡检的数要能信，得一遍遍
拿源码回核，本文的数是回核过之后的**。

**按钮脸在 `ui.Column` 里链 `Grow`/`Height` 的：0 处。** 字段脸同情形 24 处（`Grow` 15、
`Height` 9）：`Height` 那 9 处是 `ipscan` 登录与用户中心给 7 颗 `TextInput` 定高（`ui_auth.go:165`、
`ui_usercenter.go` 六处）加 `lua`/`serial` 那份同名面板给 `TextArea` 定高，合法；`Grow` 那 15 处里
7 处链在 `input.TextArea` 上（`mqtt` 的 rail/shell/explorer/messages）——多行文本域在纵列里吃
剩余高度本就是它该有的样子，另 8 处是 `TextInput`（`issh` 2、`modbus` 2、`lua` 1、`serial` 1、
`mqtt` 1、`network` 1）。抽两处看过：`modbus/internal/app/ui_modbus_railtools.go:151` 是「标题在
上、字段在下」那一列里让字段吃掉剩余高度（有意），`issh/internal/app/ui_ssh_ask.go:162` 则在
`ui.Column` 里写 `s.Grow(1), s.MinWidth(0)`——那对属性是给横排准备的，看着像把 Row 里的写法照抄
进了纵列，值得宿主自己复核一处（属那仓的事，本次不动）。

结论因此比「不能立闸」更精确：**这条规则真正能机械判的那一型，宿主存量是 0**——闸没有存量
可清，只能当回归护栏；而要它咬得住，得先把「谁是脸」写成库内可读的名单，并接受 32% 的站点
看不清父容器（608 处里 helper 转出 95 + 走到声明头 101）。

## 规则里那条巡检命令为什么命中 0

`'Btn.*s\.Grow\(|s\.Grow.*Btn'` 跑遍 16 仓 3286 个文件，返回 **0 行**。两处都对不上：

- `Btn` 要求标识符里连着出现 b-t-n 三个字母，而库件与封装名是 `appButton`、`button.Button`、
  `badge`、`choose*`——没有一个含 `Btn`；只有宿主自己命名 `btn`/`xxxBtn` 的变量才算（出现过 `Btn`
  字面的有 129 个文件，但与 `.Grow(` 同一行的只剩 10 行）。
- 它钉死别名 `s.`，而宿主多数文件不带别名导入 `style`：实测 `style.Grow(` 1213 行、`s.Grow(` 519 行、
  `mygostyle.Grow(` 7 行（`modbus`）。

把两条都放宽成 `'Btn.*\.Grow\(|\.Grow\(.*Btn'` 也只有 10 行——链一跨行（`btn := appButton(...)` 换行
再 `.Style(...)`）就断在第一行之外。巡检命令需要改成「认被链件的构造器名 + 两种别名都收」，
或者干脆走 AST；这属于各仓规则文本的修订，本次只记录，未动手。

## 对照基数与盲区（本文的数只到这里）

- **误报基数**：同一批文件里，链在容器件与文本件上的轴属性有 935 处（`typography.Text` 428、
  `layout.ScrollArea` 377、`appTable` 52、`display.Avatar` 24、`feedback.Progress` 15、
  `layout.SplitPanePercent` 12、`layout.Panel` 11、`data.Tree` 8、`data.Table` 4，余为零头）。
  一个只会「按包名收 button/input/appkit/data」的闸，报错量级就在这附近。
- **归约层数**：按钮脸 115 处的链层数为 0 层 67、1 层 41、2 层 5、3 层以上 2；全部 833 处为
  135 / 279 / 344 / 75。
- **盲区**：另有 622 处 `.Style(...)` 挂在变量而非调用上（`root` 72、`box` 68、`btn` 39、
  `ring` 35、`row` 29、`el` 22、`b` 20、`body` 17），本巡检归不回被链的那件——其中 `btn` 那 39 处
  十有八九是脸。要吃下这一档必须带类型信息（`go/types`），因为 `btn` 可能是 `ui.Element`、
  也可能是宿主自己的 struct 字段。所以「833 → 11」这个数是下界，不是全集。

## 建议

1. **不在 `internal/archtest` 立闸。** 四个理由：库侧没有可读的名单（要现造一份，且它得靠人维护）；
   宿主侧 11 处硬候选 0 处真 bug，按父容器分轴后那一型也是 0 处；判据真正的分水岭是
   「父容器轴向 + 同排有没有别的控件」，后两句交给 helper 就判不了；最后，库的 archtest 只跑
   在本仓，扫不到 16 个宿主——闸得住在宿主那边，而各仓的 CI 并不跑库的工具。
2. **把巡检从「断言」改成「清单」。** 想让规则文件里那条命令不再空转，最小改写是放弃 `Btn`
   这个字面、改认构造器名，并让 `s.` 与 `style.` 两种别名都收；愿意带工具的话，把这份巡检
   落成 `tools/chaincheck`，跑一次出十几行，人读一遍即可——它的价值是
   「这一轮新引入了几处替控件挑轴的写法」，不是「红不红」。
3. **若将来非闸不可，唯一站得住的子集**是：「一颗脸在 `ui.Column` 里链 `Grow`/`Height`」
   （只这一条，`Shrink`/`NoShrink`/`Min*`/`Max*` 全放行，因为规则自己建议它们）。它现下 0 命中，
   意味着闸只会拦住新引入的写法，不会打扰存量——代价仍是要先有库侧名单，且必须对「交给 helper
   转出」的站点放行（误报基数 935 处倒可靠父容器避开）。

## 本文没做的事

- 没改任何仓的 `.qoder/rules/mygo.md`，也没把 `chaincheck` 落进 `tools/`——那要先定「谁跑、在哪个 CI 跑、
  名单归谁维护」。
- 没做类型级归因（变量根那 622 处未计入）。
- 没改库的契约与代码：`appkit/faces_test.go` 那 6 张脸是否扩成可导出的名单，另立议题。

## 怎么复跑

**脚本已不在盘上**：本次的巡检程序写在本机 `.tmp/chaincheck/main.go`，而 `.tmp` 既不入库、这批
现场目录事后又整体清空了——所以「复跑」目前是照上面「怎么测的」重写一遍，不是拉个命令就跑。
命令形状留在这儿，重写时照它接参：

```powershell
go run ./.tmp/chaincheck/main.go -lib . -hosts z:/gocoding/src/mygopro
```

它只依赖标准库（`go/ast`/`go/parser`/`go/token`），不进 `go.mod` 的构建对象，只读不写，跑一次出
十几行。要长期留着就别再放回 `.tmp/`：按 `tools/` 的规矩配一个自己的测试（参 `tools/demogen`、
`tools/genshots`），那也正是上文建议的第 2 条。
