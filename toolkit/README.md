# toolkit：内置的那份小工具目录

一页工具箱的「开箱即用」那一层：`Builtin()` 返回一份摆好的目录，把它交给
`tmaitools.Page` 就有左栏分节、中栏列表、右边面板。页面本身、目录数据结构、
那七件自摆的计算面板都在 [`tmaitools`](../tmaitools/README.md)，本包只剩拼合。

分层上属 tier 6，与 `shell` 同层、彼此不 import。它站在这儿的唯一理由是拼合：
`tmaitools` 与 `code` 都在 tier 5，严格向下的分层里同层够不到同层，能把两边的
面板写进同一份目录的只有这一包。只要页面、不要内置目录的宿主直接 import
`tmaitools`，自己拼 `[]tmaitools.Group` 即可。

## 本层提供

| 入口 | 说明 |
|---|---|
| `Builtin` | 一份内置目录，返回 `[]tmaitools.Group`，可直接喂给 `tmaitools.Page` |

`Builtin` 里那四节十二件：

| 分节 | 工具 | 面板来自 |
|---|---|---|
| Numbers & bits | 进制、位掩码、字节序、IEEE 754、hex dump、CRC | `tmaitools` |
| Encoding | Base64、URL 编解码、JSON 格式化 | `code`（URL 那件是 `tmaitools`） |
| Text & pattern | 正则测试 | `code` |
| Digest & time | SHA-256、Unix 时间 | `code` |

## 用法

```go
groups := toolkit.Builtin()
page := tmaitools.Page(&a.toolSection, &a.toolName, groups, tmaitools.PageOptions{
	Words: tmaitools.PageWords{Title: "Toolbox"},
})
```

加自己的一件，就往返回的那节 `Tools` 里 append，或者再并一个 `Group`——
`Page` 会替你校验 id 撞号与图标名（装配那一轮 `panic`，不等人点到那行）。

```go
groups := append(toolkit.Builtin(), tmaitools.Group{
	ID: "modbus", Name: "Modbus", Tools: []tmaitools.Tool{{
		ID: "lrc", Name: "LRC checksum", Icon: "calculator",
		Build: func() { a.modbusLRC() },
	}},
})
```

## 状态住在哪儿

内置这几件的输入值住在包级的 `draft`（文本、Base64、JSON、哈希、帧字节、正则
两框）与 `nums`（进制、掩码、字节序、位宽、单精度）里，整应用共用一份。放在包级
而不是页面里，是因为页面随宿主换页重装，人敲进去的半截文本与算到一半的数不该被
抹掉；代价是同仓开两页工具箱会读到同一串字。

要各窗独立、或要把值存进配置，就别用 `Builtin`——在自己的 `Group` 里把 `Build`
绑宿主自己的变量，`tmaitools` 那几件与 `code` 那几件都只认宿主给的指针。

`Name` 与 `Description` 是英文：库没有自己的翻译器（见 `tmaitools.PageWords`）。
宿主换语言时遍历一遍改字段，或干脆在自己的 `Group` 里另立同名工具，整条 `Builtin`
不要。

```go
import "github.com/barryzxy/iotgo-mygo/toolkit"
```
