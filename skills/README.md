# skills/

本目录放**这份库自己的 Agent 技能**：把「该用哪个件、签名是什么、哪些写法是红线」收拢成
一份可被 AI 助手加载的索引，免得每个宿主仓各抄一套、抄完就过期。

## 目录

```
skills/iotgo-mygo/
├── SKILL.md            # 入口：Setup / Workflow / 逐包索引（frontmatter 里的 description 决定它何时被触发）
└── references/
    ├── usage.md        # 写界面的规则：1.0 装配、信号、主题、外壳、间距
    ├── packages.md     # 分包与分层：tier 表、ours、签名规则适用范围、四条 1.0 守卫
    ├── icons.md        # 图标：icon / brand / flag 的取法、投放契约、语义到 kebab 名
    └── testing.md      # 测试：uitest.Open 的四项报告、该写与不该写的测试、提交闸门
```

链接约定：`references/…` 相对本技能目录；**其余链接一律按库根相对**（`docs/api/theme.md`、
`uitest/uitest.go`）。库里读到它就是当前目录，宿主里读到它要先经 `go.mod` 的
`replace => ../iotgo-mygo` 问出库根，所以安装到别处也不会指向一个不存在的目录。

## 谁是权威

**只有这份是权威。** 各宿主仓 `.agents/skills/iotgo-mygo/` 下的副本是历史快照，很多还停在
旧组件库（Onevra）时代的写法——`ui.Row(c)`、`.Clicked()`、`components.Choose*` 都不属于 1.0。
不要反向同步（拿宿主的副本改库里的这份）。宿主需要新口径时，改这里，再让宿主重新取一份。

## 改库时怎么维护这份

- 加了顶层包：补 `SKILL.md` 索引一条 + `references/packages.md` 的 tier 表（并按 `Makefile` 说明登记）。
- 改了导出件的签名或 Options：`make gen` 重生成 `docs/api`，技能里点名的件名才不会指空。
- 抬 MyGo 版本：`Setup` 里 pin 的那一行、`references/usage.md` 的调用模型都要跟着改；
  「已删掉的 API」由 `internal/archtest` 的四条守卫兜底，写进 `packages.md`。
- 件名可以拿生成页对：库里 `docs/api/<包>.md` 是 `### \`Name(…\`` 的形状，脚本比对最省事。

## 安装到本机

Qoder 读两处技能：项目级 `<仓>/.agents/skills/`，用户级 `%USERPROFILE%\.qoder\skills\`。
装在用户级，家族里每一仓都够得着。PowerShell：

```powershell
# 复制一份（脱离仓库也读得到）
Copy-Item -Recurse -Force .\skills\iotgo-mygo "$env:USERPROFILE\.qoder\skills\iotgo-mygo"

# 或者做成 junction，跟着仓库走（改一次全机生效，删链接不影响源目录）
New-Item -ItemType Junction -Path "$env:USERPROFILE\.qoder\skills\iotgo-mygo" `
  -Target (Resolve-Path .\skills\iotgo-mygo).Path
```

装完在该目录里应当能看到 `SKILL.md` 与 `references/` 四个文件。用 junction 时别把
`iotgo-mygo` 再嵌一层（`skills\iotgo-mygo\iotgo-mygo\SKILL.md` 是不会被认出来的）。
