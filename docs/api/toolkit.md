# toolkit

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Page(section *string; tool *string; groups []Group; o PageOptions) ui.Element`

Page 画一整页工具箱：左栏分节、中栏工具列表、右边面板区，最右是宿主自己的侧栏。

```go
page := toolkit.Page(&a.toolkitSection, &a.toolkitTool, append(toolkit.Builtin(), mine),
	toolkit.PageOptions{Words: toolkit.PageWords{Title: "Toolbox"}})
```

## 函数

### `Builtin() []Group`

Builtin 返回目录里自带的那几件，宿主 append 自己的 Group 就能往上加。

### `List(groups []Group; sectionID string; query string) []Hit`

List 返回中栏此刻该列出的行。

### `Matches(needle string; t Tool) bool`

Matches 报告工具是否命中 needle，needle 须已过 NormalizeQuery。

### `NormalizeQuery(q string) string`

NormalizeQuery 把输入框里的词收成可比对的形态：去首尾空白，转小写。

## 类型

### `type Group { ID, Name string; Sections []Section; Tools []Tool }`

### `type Hit { Tool Tool; Section Section; Cross bool (Cross 为真说明这一条是搜索跨全目录捞来的，行上要把分节名标出来；) }`

### `type PageOptions { Words PageWords (Words 是页面上的每一句话，留空的字段用英文默认。); LeftSize, ListSize, CenterSize *float32 (LeftSize 是分节栏宽，ListSize 是工具列表宽，CenterSize 是「列表加面板」); Right func() (Right 是宿主挂在最右的那一栏：本应用的侧栏、笔记、日志。给 nil 就没有第四栏，); RightOpen *bool (RightOpen 绑右栏的开合，默认合上：一进来就摆四栏，操作员先要找的是工具，); OnPick func(tool Tool, section Section) (OnPick 在选中的工具换件时调用，宿主拿它同步路由或记「最近使用」。) }`

### `type PageWords { Title string (Title 是左栏顶上的页名，留空就不占一行。); NavLabel string (NavLabel 给左栏整栏当无障碍名。); ListTitle string (ListTitle 是中栏列表的抬头。); Count string (Count 跟着列表条数，须含一个 %d。); SearchLabel, SearchPlaceholder string (SearchLabel 与 SearchPlaceholder 是搜索框自己的说法。); SearchSub string (SearchSub 是搜索态下替掉分节名的那一行副标。); SectionEmpty string (SectionEmpty 用于分节里一件工具都没有。); SearchEmpty string (SearchEmpty 用于一个命中都没有。); MainEmpty string (MainEmpty 用于选中的工具没有 Build，面板区空着。); ToggleSide string (ToggleSide 是右栏工具条那颗的无障碍名与 tooltip。) }`

### `type Section { ID, Name string; Tools []Tool }`

### `type Tool { ID string (ID 既是路由标识也是搜索字段，须在本页目录里唯一。); Name string (Name 是列表行的标题，同时用作无障碍名。); Description string (Description 说明这件能算什么，排在名称下面。); Icon string (Icon 是列表行图标的 kebab 名，留空退成 toolbox。); Keywords []string (Keywords 收别名与缩写（endianness、IEEE754 这类），只喂搜索。); Fill bool (Fill 把面板区整个交给工具，外面不再套滚动条：); Build func() (Build 画工具面板，在页面的绘制轮里调用。留空面板区显示占位文案。) }`

