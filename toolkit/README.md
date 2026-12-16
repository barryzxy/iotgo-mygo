# toolkit：小工具箱的一页

把「一堆各自独立的小工具」装进同一页：左栏分节、中栏工具列表、右边面板区，
最右留给宿主自己的侧栏。参考实现是 tiny-rdm 网页版的 `views/toolkit`。

分层上属 tier 6，与 `shell` 同层：它向下 import 各叶子类目（这里直接接的是
`code` 的现成面板），但不 import `shell`——工具箱要的是一扇已经开好的窗，
不是开窗的活。

## 本层提供

| 入口 | 说明 |
|---|---|
| `Page` | 整页三栏（+ 宿主右栏）。签名为 `Page(section, tool *string, groups []Group, o PageOptions)` |
| `Tool` / `Section` / `Group` | 目录的三层：一件工具、一档可点的分节、一个大分类 |
| `Builtin` | 库自带的那几件（Base64、JSON、SHA-256、Unix 时间），直接接 `code` 的面板 |
| `PageOptions` | 文案、三根可拖宽度、右栏插槽与开合、选中回调 |
| `PageWords` | 页面上的每一句话，留空的用英文默认；库不带翻译器 |
| `List` / `Matches` / `NormalizeQuery` / `Hit` | 中栏该列哪些行、怎么命中，纯函数，宿主可自拼筛选 |

## 加一件工具

宿主只需 append 一条 `Tool`，不必改页面、不必自己画列表：

```go
groups := append(toolkit.Builtin(), toolkit.Group{
	ID: "grp-hw", Name: "Hardware",
	Sections: []toolkit.Section{{
		ID: "resistor", Name: "Resistor",
		Tools: []toolkit.Tool{{
			ID: "bands", Name: "Band code", Description: "Read a 4-band resistor.",
			Icon: "circuit-board", Keywords: []string{"color code", "ohm"},
			Build: func() { myToolPanel() },
		}},
	}},
})
page := toolkit.Page(&a.toolkitSection, &a.toolkitTool, groups, toolkit.PageOptions{})
```

`ID` 全目录唯一（它是路由标识，不是本节内的序号），`Icon` 必须是 `icon.Must`
认得的 kebab 名。这两条连同缺 id、缺名称、分节撞号，都在 `Page` 装配那一趟
`panic` 出来，不等人选到那一行才发现。

## 状态住在哪儿

- 「在看哪一节」「在用哪件」是宿主的两根指针：页面经 `kit.MirrorPtr` 镜像成信号，
  所以宿主在别处写它（快捷键、存档恢复、rail 上的最近使用），页面下一帧跟上；
  页面自己补齐的默认选中也写回这两根指针。
- 搜索词不是宿主的状态：它是这一页的临时输入，页面拆掉它就没了。
- 工具的输入值住在你自己的 `Build` 闭包里。`Builtin` 那几件共用一份包级 `draft`，
  为的是页面随换页重装时不把人敲了半截的文本清掉；要各窗独立或落盘，
  就在自己的 `Group` 里绑宿主自己的变量。

整棵树只装配一轮：换分节、换工具、改搜索词、开合右栏各自由自己的信号重画那一块。
搜索时列表重排但面板区不动——人一边搜一边看的那件工具不该被搜索结果换掉。

```go
import "github.com/barryzxy/iotgo-mygo/toolkit"
```
