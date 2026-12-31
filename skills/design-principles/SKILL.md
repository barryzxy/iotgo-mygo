---
name: design-principles
description: "IoTGo 家族的设计原则，从各仓最近 100 次提交（21 个目录、去重后 1704 笔）里反复被接受、拒绝或改口的方案提炼而出。做界面取舍、决定是否新造一个组件、铺同一套规矩到兄弟仓、写测试或加闸门、判断某个视觉效果该留该撤时使用。这里记的是「为什么这么定」，具体的件名与签名查 iotgo-mygo 技能与该仓的 .qoder/rules/mygo.md。"
---

# design-principles

> 这份技能不列 API，只记**决策倾向**：哪些做法你反复接受、哪些反复整刀撤掉、哪些改过口。
> 证据是设计库与二十条应用支各自最近 100 次提交；每条原则都带仓名 + 短 hash + 日期，能回查正文里的原始理由。
> 冲突时以该仓 `.qoder/rules/mygo.md` 与库的 `docs/api/` 为准——那些是事实，这份是取向。

## 怎么用

1. 动手前先扫一眼下面六条：你要做的事命中哪一条，就照那条的口径选路。
2. 命中不了、但你觉得「这事以前讨论过」时，按 hash 去查提交正文，别照记忆写。
3. 每条原则的「不要做」是**实际被否过的方案**，不是假设。绕过它要么先在提交说明里写清新证据，
   要么就当没这条——最忌讳的是默默做回被否的那个形状。

## 六条原则

| # | 一句话口径 | 反复出现的形态 | 展开 |
|---|---|---|---|
| 1 | 一件事只有一个权威出处，能上收就别养副本 | 接受：搬进库；拒绝：仓内第二份 | [authority.md](references/authority.md) |
| 2 | 视觉方案以实机为准，不成立就整刀撤，不留补丁 | 拒绝：花哨效果、重复信息、改不了决策的指示 | [visual.md](references/visual.md) |
| 3 | 版式：件报自己最常见的默认，宿主的特殊需求链在返回值上 | 改口：从「件不得自报」到「三方裁决」 | [placement-state.md](references/placement-state.md) |
| 4 | 状态归宿主所有，且必须活得过一轮重装配 | 接受：rev 岛 / 外持 ScrollState / 库兜草稿 | [placement-state.md](references/placement-state.md) |
| 5 | 闸门必须能咬人：宁可没有，不要一条会假绿的检查 | 拒绝：静态扫描冒充判断、静默空转的守卫 | [gates-words.md](references/gates-words.md) |
| 6 | 只问必要的那一句；问过不重问，答完必须说得清 | 接受：改只读、向用户索要；拒绝：二次登录、猜原因 | [visual.md](references/visual.md) |

## 两条附节（不占原则名额，是操作口径）

- **家族落地**：一条规矩定了之后怎么铺到全族（先定一仓 → 同批铺开 → 就地补测试与词条 → 撤掉铺路工具）。见 [authority.md](references/authority.md) 末节。
- **文案登记**：界面交给库画之后，词条怎么跟着搬、闸门怎么装。见 [gates-words.md](references/gates-words.md) 末节。

## 证据的读法（避免误用这份技能）

- **二十个宿主目录不是二十个仓库。** `tmai-iotgo` 是一个仓库，`tmai-iotgo-atcmd`、
  `tmai-iotgo-modbus`……是它的一个个 **worktree**，一条应用支一个目录（`git -C tmai-iotgo worktree list` 可查）。
  所以**任何 hash 在任何宿主目录里都 `git show` 得动**，这不能证明它属于那个应用。
  定归属只有两条路：`git -C tmai-iotgo branch --contains <hash>` 看它落在哪几条支上，
  `git -C tmai-iotgo show <hash>:go.mod` 看当时是哪个模块。分叉之前的提交被多条支共用，
  本文引用时写的是**今天仍读得到它、且内容确实属于它的那条支**。
- **一条规矩铺开 = 同标题、各支不同 hash**；**同一个 hash 出现在几条支上 = 共享历史**，不算铺开。
  例：`125a5f58`（收口构建入口）在 `serial` 与 `lua` 是同一条历史；而「云平台应用名称改为只读」
  是 **15 个不同 hash 落在 19 条应用支上**（其中 `99cf962a` 一条被 main/mygo/tpm 三支共用）。
  引用时宁可写仓名 + hash 两个，只写 hash 会被误读。
- 提交正文里的「按用户口径」「按反馈」是**硬证据**（`tmai-iotgo-float fff4a326`、
  `tmai-iotgo-bridge 59b066ee`），可以直接当原则引用；正文里只写了做法没写理由的，
  引用时说明「这条只有事实、没有理由」。
- 六条原则的证据截至 2026-12-30。库的公开面变了（尤其 `theme.For`、`button/place_test.go`、
  `layout.TriPane` 这三处），先回查该仓最新提交再套用。

## 已知的边界与没写进来的东西

- **不覆盖 Onevra 时代**：`github.com/oneo-me/onevra` 已从家族摘除（modbus `9f942358`、
  mqtt `70f6bb45` 等于 12-06 `chore(Makefile): 移除 upgrade-onevra 目标与 ONEVRA 变量`，
  mqtt `1520e4dc` 12-16 连 go.mod 一并摘掉），那份写法的旧结论一律不采信。
- **`modbuscore` 是唯一仍走「双支字节副本 + 对账」的例外**：两个 worktree 导不了彼此的包，
  所以 `tmai-iotgo-modsim` 留着 `synccore` 与 `core.sum`。库上收那一批里说得最清的是
  `tmai-iotgo-modbus f1f668b9`（12-11）：「六仓共享库里一份之后没有东西要对，
  **只剩 `modbuscore` 还在 modbus 与 modsim 两个分支之间走**」。分工口径写进文档的是
  `tmai-iotgo-modsim 82fc0ee5`，双份纪律在 `AGENTS.md` 的 The shared core 一节。
  原则 1 的「别养副本」不否掉它——它记的是「没有第三个去处时才副本 + 对账」。
- **发布与仓库卫生口径没写成原则**（`make release` 一条命令、Linux 只出 deb、根目录 exe
  不入库、LF 统一）：证据充足，但那是工程流程，不是设计取舍。需要时查
  `tmai-iotgo-float RELEASING.md` 与各仓 Makefile。
