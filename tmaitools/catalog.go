package tmaitools

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
)

// Tool 是工具箱里的一件：中栏列表的一行，选中后在面板区画出它自己。
type Tool struct {
	// ID 既是路由标识也是搜索字段，须在本页目录里唯一。
	ID string
	// Name 是列表行的标题，同时用作无障碍名。
	Name string
	// Description 说明这件能算什么，排在名称下面。
	Description string
	// Icon 是列表行图标的 kebab 名，留空退成 toolbox。
	Icon string
	// Keywords 收别名与缩写（endianness、IEEE754 这类），只喂搜索。
	Keywords []string
	// Fill 把面板区整个交给工具，外面不再套滚动条：
	// 自绘波形、虚拟表格这类自己接管滚动的件用。
	Fill bool
	// Build 画工具面板，在页面的绘制轮里调用。留空面板区显示占位文案。
	Build func()
}

// Section 是目录里可点的一档：左栏的一行，点它列出它的工具。
type Section struct {
	ID, Name string
	Tools    []Tool
}

// Group 是目录的顶层：一个大标题，收纳若干 Section。
// 只给 Tools 不给 Sections 时等价于一个与它同名的分节，小目录不必套两层。
type Group struct {
	ID, Name string
	Sections []Section
	Tools    []Tool
}

// sections 展开一档里点得着的分节。挂在 Group 上的 Tools 排在最后，
// 于是「先给分组、再补几件散的」这种写法也照得见。
func (g Group) sections() []Section {
	out := make([]Section, 0, len(g.Sections)+1)
	out = append(out, g.Sections...)
	if len(g.Tools) > 0 {
		out = append(out, Section{ID: g.ID, Name: g.Name, Tools: g.Tools})
	}
	return out
}

// allSections 按目录顺序摊平全部分节，左栏与搜索都从这一条走。
func allSections(groups []Group) []Section {
	var out []Section
	for _, g := range groups {
		out = append(out, g.sections()...)
	}
	return out
}

// sectionByID 找分节，找不到返回零值。
func sectionByID(groups []Group, id string) (Section, bool) {
	for _, sec := range allSections(groups) {
		if sec.ID == id {
			return sec, true
		}
	}
	return Section{}, false
}

// toolByID 在全目录里找一件工具，连同它的分节一起回，
// 因为列表行与面板区都要知道它属于哪一档。
func toolByID(groups []Group, id string) (Tool, Section, bool) {
	for _, sec := range allSections(groups) {
		for _, tl := range sec.Tools {
			if tl.ID == id {
				return tl, sec, true
			}
		}
	}
	return Tool{}, Section{}, false
}

// glyph 是列表行图标的名，留空退成整页的招牌那一只。
func (t Tool) glyph() string {
	if t.Icon == "" {
		return "toolbox"
	}
	return t.Icon
}

// check 在装配时把目录的硬错误报出来：缺 id 或缺名称的行没法点，
// 撞号的 id 会让选中态跳到另一件上去，图标名不在库内本来就要在取用时 panic，
// 提前到这一趟是为了让报错指向目录而不是某个绘制回调。
func check(groups []Group) {
	if len(groups) == 0 {
		panic("tmaitools: Page needs a catalog")
	}
	sections := map[string]bool{}
	tools := map[string]bool{}
	for _, g := range groups {
		if g.ID == "" || g.Name == "" {
			panic(fmt.Sprintf("tmaitools: group %q needs an id and a name", g.ID))
		}
		for _, sec := range g.sections() {
			if sec.ID == "" || sec.Name == "" {
				panic(fmt.Sprintf("tmaitools: section %q needs an id and a name", sec.ID))
			}
			if sections[sec.ID] {
				panic(fmt.Sprintf("tmaitools: duplicate section id %q", sec.ID))
			}
			sections[sec.ID] = true
			for _, tl := range sec.Tools {
				switch {
				case tl.ID == "":
					panic(fmt.Sprintf("tmaitools: tool in section %q has no id", sec.ID))
				case tl.Name == "":
					panic(fmt.Sprintf("tmaitools: tool %q has no name", tl.ID))
				case tools[tl.ID]:
					panic(fmt.Sprintf("tmaitools: duplicate tool id %q", tl.ID))
				}
				tools[tl.ID] = true
				if tl.Icon != "" {
					icon.Must(tl.Icon)
				}
			}
		}
	}
}

// joined 把搜索要比对的字段拼成一块小写文本，顺序与文档一致。
func (t Tool) joined() string {
	return strings.ToLower(t.ID + "\n" + t.Name + "\n" + t.Description + "\n" + strings.Join(t.Keywords, "\n"))
}
