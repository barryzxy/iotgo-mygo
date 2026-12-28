package block

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Person 是一名成员。Status 是那枚圆点，Role 既是卡上的一句也是筛选的一条。
type Person struct {
	Name   string
	Role   string
	Detail string
	Status display.PresenceStatus
}

// TeamDirectoryOptions 是文案。Roles 交给 FilterSearch 记勾了哪几条。
type TeamDirectoryOptions struct {
	Title string
	// Search 是搜索框的提示语，兼作它的无障碍名。
	Search string
	// Empty 是一个人都没剩下时那句。
	Empty string
	// Roles 是宿主存下的已勾选角色；nil 就没筛选项，这块不收。
	Roles *[]string
	// Presence 依次给 Offline、Online、Away、Busy 四态说话。
	Presence [4]string
}

// TeamDirectory 是一份成员名录：一句搜索加一排角色筛选，底下是一格一格的头像卡。
// 点一格把那个人的名字写回宿主的 picked，搜与筛也都读宿主那两只指针，
// 所以名录本身不留任何东西——换一屏再回来，勾着的人和选着的人还在。
func TeamDirectory(people []Person, query *string, picked *string, o TeamDirectoryOptions) ui.Element {
	c := ui.Current()
	if query == nil || picked == nil || o.Roles == nil {
		panic("block: TeamDirectory needs a query, a pick and a role list")
	}
	def(&o.Title, "Team")
	def(&o.Search, "Search the team")
	def(&o.Empty, "Nobody by that name")
	for i, word := range [...]string{"Offline", "Online", "Away", "Busy"} {
		def(&o.Presence[i], word)
	}
	t := ui.Untrack(c.Theme)
	filters := make([]string, 0, len(people))
	for i, p := range people {
		if p.Name == "" || p.Status > display.PresenceBusy {
			panic(fmt.Sprintf("block: TeamDirectory person %d needs a name and a known status", i))
		}
		if p.Role != "" && !slices.Contains(filters, p.Role) {
			filters = append(filters, p.Role)
		}
	}
	if len(filters) == 0 {
		panic("block: TeamDirectory needs at least one person with a role")
	}
	q, who, some := host(query), host(picked), list(o.Roles)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.SingleLine(true))
		input.FilterSearch(query, filters, o.Roles, input.FilterSearchOptions{Placeholder: o.Search})
		// 搜与筛都要跟着宿主那两个数重排，而 Children 的体只跑装配那一轮：整张网格
		// 因此包在一座岛上，搜索框本身不被重做（不然每敲一键丢一次焦点）。
		ui.DynamicOn(func() sift {
			return sift{word: strings.ToLower(q.Get()), kept: strings.Join(some.Get(), "|")}
		}, func(see sift) {
			listed := make([]func(), 0, len(people))
			for _, p := range people {
				if see.kept != "" && !strings.Contains("|"+see.kept+"|", "|"+p.Role+"|") {
					continue
				}
				if see.word != "" && !about(p, see.word) {
					continue
				}
				listed = append(listed, personCard(p, who, picked, o))
			}
			if len(listed) == 0 {
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
				return
			}
			layout.AutoGrid(t.Space(26), listed)
		})
	})
	return root
}

// about 报一个人的名字、角色或那一句里有没有查找词：小写比，够用。
func about(p Person, word string) bool {
	for _, field := range [...]string{p.Name, p.Role, p.Detail} {
		if strings.Contains(strings.ToLower(field), word) {
			return true
		}
	}
	return false
}

// sift 是名录那两座读数的合形：查找词与勾了哪几条角色。角色是一串，
// 串进不了可比的键，所以拼起来再比。点人那一读不在这里：卡片的边框走
// 绑定，换选中的那个人用不着把整张网格重排一遍。
type sift struct {
	word string
	kept string
}

// personCard 画一格：头像、名字、角色、那枚在线点。整格可点。
func personCard(p Person, who *ui.Signal[string], picked *string, o TeamDirectoryOptions) func() {
	return func() {
		c := ui.Current()
		t := ui.Untrack(c.Theme)
		face := kit.Card().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Start))
		// 选中只换边框颜色：这一读走在绑定里，所以点一格不重做卡片，悬停也不丢。
		face.Style(s.BorderColor(func() s.Color {
			if who.Get() == p.Name {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}))
		kit.Press(face).Focusable().Label(p.Name).OnClick(func() { *picked = p.Name }).Children(func() {
			display.Avatar(p.Name, nil)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(p.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.SingleLine(true))
				kit.Muted(p.Role).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true))
				if p.Detail != "" {
					kit.Muted(p.Detail).Style(s.FontSize(t.Rem(0.7)), s.SingleLine(true))
				}
			})
			display.Presence(func() display.PresenceStatus { return p.Status }, func() string { return o.Presence[p.Status] })
		})
	}
}
