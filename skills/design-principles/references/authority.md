# 原则 1：一件事只有一个权威出处

**口径**：同一份实现只允许有一个「可认的地方」。能上收设计库就上收，能装到用户级就装到用户级；
宿主只留一层薄桥（填 Options、接钩子），不留第二份逻辑。中间那些过渡形态——仓内副本、
跨分支字节镜像、对账脚本——都算欠账，一旦权威就位就要连着把对账机制一起撤掉。

## 接受过的形态（按时间线，这是一条改过两次口的路）

1. **最早：每仓自己写一份**。笔记本、页签、smithchart、组态画面都在宿主里各有一份。
2. **中间：兄弟分支之间镜像副本 + 清单对账**（11 月底）。六仓用 `notes.sum` / `tabsx.sum`
   和 Makefile 的 `notes-check` / `sync-notes` / `push-notes` 守「两个 worktree 字节一致」——
   因为一个 worktree 导不了另一个 worktree 的包，只能各存一份：
   - `tmai-iotgo-issh ad320c7d`（11-27）`notes: 取回兄弟分支那一份笔记本库（含清单与漂移测试）`
   - `tmai-iotgo-mqtt 59ca91e5`、`tmai-iotgo-mqttbroker aa0cd1d1`、`tmai-iotgo-atcmd ec85ffef` 同一标题，
     `f53296d1` 那一条则是 `lua` 与 `serial` 分叉之前的同一笔；`tmai-iotgo-ipscan d89fe4f1`（11-28）写得最直白：
     `notes: 把笔记本那一套库同步到二期，字节照抄 modbus`。
3. **终态：上收设计库，副本与对账一起退场**（12 月中）。这一步是**主动改口**，不是顺手清理：
   - `tmai-iotgo-mqtt 174e171e`（12-16）正文：「如今笔记本与页签都住进了
     `github.com/barryzxy/iotgo-mygo`……**只有一份可认，可对账的东西也就没了**」。
   - `tmai-iotgo-ipscan bec5b88c`（12-18）：手写的笔记本窗口、编辑、导出、草稿、斜杠菜单、
     表格、图片、状态整体撤下改调库的 `notebook`，**净减 5994 行、增 197 行**，只留
     `notebook_bridge.go`（正文逐字：把「文案、日志、旧库键值盘、设置里的视图、重绘、
     主题、托盘与域内链接钩子」填进 `notebook.Options`）。
   - `tmai-iotgo-modbus f1f668b9`（12-11）：删包内 29 个 Go 文件与 `notes.sum`、16 处 import
     改指库，同时删掉 `drift_test.go` 里的 `TestNotesPackageIsCanonical` 与 Makefile 三个动词。
   - `tmai-iotgo-mygo c8c3beb3`（12-06）「两份逐字节相同的副本没必要再养」删 `internal/smithchart`；
     `f2304d59`（12-06）删 `internal/scada` 整包改用库的 `flow`；`5de1bf4d`（12-11）撤对账通道。
     这三笔落在 `mygo` 与 `tpm` 分叉之前的同一段史上（当时 `go.mod` 还叫 `tmai-iotgo`）。
   - `tmai-iotgo-mqttbroker 8124abaa`（12-15）说得最完整：「`internal/notes` 与 `internal/tabsx`
     都是『一份代码交两个仓』的共享包……一个 worktree 导不了另一个 worktree 的包，只能各存一份」，
     两个目录连同 app 层那批 `note_*.go`一起撤下，只留 `notebook_bridge.go`「那一层薄壳」。
4. **对账工具自身也要退场**：权威一旦成立，留着同步脚本反而是错的提示——
   `tmai-iotgo-mqtt da01fa96`（12-16）正文：「**留着它反而像是「改了 internal 下的包还得同步到
   别的仓去」的提醒，而事实是没有别处**」；同批 `tmai-iotgo-caddy 95747e4d`、
   `tmai-iotgo-mqttbroker b45de241`。

## 同一条判断也管文档与技能

技能副本的处置是这条原则最新的一次落点，而且方向明确到「宁可让文件不在仓里」：

- **权威在库**：`iotgo-mygo 7f4236b3`（12-30）`docs: 补 skills/README.md，写清权威归属与本机
  安装方式`，README 里那句是硬口径：「**只有这份是权威……不要反向同步**（拿宿主的副本改库里的这份）」。
- **宿主清副本**：九仓 12-30 各一条不同 hash 的
  `chore(skills): 删掉仓内的 iotgo-mygo 技能副本，改用用户级那一份`
  （caddy `2dcbf1e3`、issh `5565129e`、lua `11776c91`、modsim `1fb5565b`、mqtt `1a70ccc5`、
  mqttbroker `fac5b3e4`、tmai-iotgo-mygo `488addaf`、serial `716de554`、tpm `ae708c25`）。
  caddy 正文给了理由：「**同名时项目级顶掉用户级，库里更新了这份不会跟着走，
  助手读到的是过期签名**」。
- **改口过程**：同一个问题 12-16 先走的是「用库那份覆盖本仓副本」（`tmai-iotgo-tpm d5595e2f`），
  12-30 才定成「副本压根不该存在」。也就是说：**修副本不是解，去掉副本才是解**。
- 库自己那一份要跟着更新，不然权威就是假的：`iotgo-mygo e8b37d3e`（12-30）
  `docs(skills): 把 iotgo-mygo 技能对齐库当前的公开面`。

## 不要做

- **不要在宿主另起一件库里已有的事**：库里没有对应能力时明确说明并给 MyGo 原生方案，
  而不是为了「一次调用」在 `internal/app` 新造一件（各仓规则都写了这句）。
  反面教材是同一天里被撤掉的那类：`3dbfd9c4`（11-15，`mqttbroker` 等十条支共有的那段历史）
  「删掉搬走页面之后留下的那些只写不读的零件」、`tmai-iotgo-ipscan 807f982c`（12-18）
  「删掉 `internal/app/ipscan.go` 里两个没有调用点的函数」。
- **不要把同一份信息写两遍**（代码与文档同罪）：`tmai-iotgo-mygo dabb51bf`（12-29）把 `w`/`h`
  并进节点表，理由就是「免得同一个尺寸在两处各写一遍、改一处漏一处」。
- **不要把 keys / 常量在宿主再抄一份**：`tmai-iotgo-mqttbroker` 规则里那句「键名不住在本仓定义……
  本仓再抄一份，改一边漏一边，等于把用户写过的东西判成没写过」。
- **不要在库里留宿主的专属件**：跨仓移植能力时不搬无调用点的源实现专属件（家族已定过的取舍）。

## 判据（三问）

1. 这个东西**别处已经有人维护了吗**？有 → 宿主只写桥（`Options` + hooks），别写第二份。
2. 现在没有，但**两个以上仓会要**？→ 先上库里那份，别先建 `tools/synccore` 这类对账通道。
3. 宿主这份**只剩桥了没有**？桥之外还有逻辑 → 说明上收没做完，继续搬。

---

# 附节：家族落地口径（一条规矩怎么铺到全族）

这是**有意的做法**，不是各仓顺手撞出的巧合。已确认的形态：**先在一仓（通常是设计库或
`tmai-iotgo-modbus`）定下口径 → 同批改标题、各仓不同 hash 地铺下去 → 每仓就地补测试与词条 →
CHANGELOG 记一笔 → 把为对齐而建的临时机制撤掉**。

近两月铺开得最宽的几批。计数口径：二十个宿主目录是 `tmai-iotgo` 的二十条应用支（含 `main`），
下面第一列是**收到这条规矩的应用支数**，第二列是**独立 commit 数**——同一个 hash 挂在多条支上
只算一笔（那通常是分叉之前的共用历史），所以两个数不相等才是正常的：

| 批次 | 日期 | 标题 | 落到（支 / hash） |
|---|---|---|---|
| 接入 make release | 12-17 | `Makefile：接入 make release，一条命令全平台构建与发布` | 17 / 16 |
| 收口构建入口 | 12-18 | `chore: 收口 <仓名> 的构建入口，撤下 1.0 迁移的遗留件` | 16 / 17 |
| 裸 make 指 help | 12-18 | `chore(build): Makefile 定下段落顺序并把裸 make 指向 help` | 14 / 13 |
| 图标与国际化约定 | 12-04 | `docs: 新增图标与国际化约定规则` | 19 / 15 |
| 云平台应用名只读 | 11-27、-29 | `fix(settings): 云平台应用名称改为只读，不再开放编辑` | 19 / 15 |
| 统一 LF | 12-01 | `chore: 新增 .gitattributes 与 .editorconfig，统一换行为 LF` | 16 / 11 |
| 顶部让位交回壳 | 12-14 | `fix(app): 顶部让位交回库的壳，用户中心不再双倍空高` | 9 / 8 |
| 技能副本退场 | 12-30 | `chore(skills): 删掉仓内的 iotgo-mygo 技能副本，改用用户级那一份` | 9 / 9 |
| Ring 真环形缓冲 | 12-14 | `fix(<域>): Ring 改成真环形缓冲，满额后不再整片搬家` | 5 / 4 |

两个方向的偏差都出现过：「收口构建入口」hash 比支数多，因为 `bridge` 与 `tswg` 各连发了两笔；
「统一 LF」则是 11 笔盖住 16 条支，因为 `0cdbd7d5`（main/mygo/tpm）、`19d7dc8e`（bridge/float/tswg）、
`c38efcc6`（lua/serial）各被三条支共用。拿这张表当「铺开了多少仓」看之前，先跑一遍
`git -C tmai-iotgo worktree list` 确认支数变了没有。

铺的时候有四条实际约束，别当成「复制粘贴」：

- **参照仓先改，其余仓注明参照谁**：`tmai-iotgo-atcmd 1b0f4f82`（11-22）正文首句就是
  「参考 `tmai-iotgo-modbus` 里协议选择的三层口径」；`tmai-iotgo-mqtt 0d18bbbd`（12-16）
  直接写「modbus 的 `mbRailIcons` 只问 `w.rail == tool.id`，对齐过来」。
- **术语也要同批对齐**：`tmai-iotgo-modsim 1f21c1f4`（11-26）`统一"选择协议"的措辞，与工作台说
  同一件事`；`67357ad8` 同批「与主站对齐图标与说法」。
- **允许逐仓不同结论，不许沉默分歧**：`tmai-iotgo-network 3b982b84`（12-14）
  `fix(app): 设置页把从兄弟支抄来的说法改回本支`——照搬兄弟仓的**文字**而忘了两支出路不同，
  这在本家族算缺陷，发现就当场改回，并在正文说明为什么这一支不一样。
- **跨分支真的必须两份时**（`modbus` / `modsim` 的 `internal/modbuscore`，两个 worktree 导不了彼此的包），
  配套必须齐：`core.sum` + `drift_test.go` + `make push-core` / `sync-core` / `core-check`。
  把这条分工与双份纪律写进文档的是 `tmai-iotgo-modsim 82fc0ee5`（11-26）；
  「一个 commit 里留两份不一致就不算完成」那句话写在 `tmai-iotgo-modbus` 与
  `tmai-iotgo-modsim` 的 `AGENTS.md`（The shared core 一节），不是提交正文里的。
