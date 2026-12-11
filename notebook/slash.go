package notebook

import (
	"sort"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// noteSlashLinks 是那一排里最多列几篇双链候选。再多就没法一眼扫完，而那正是这一排存在
// 的理由——打字时手不离键盘地找到要链的那一篇。
const noteSlashLinks = 12

// noteSlashAsk 认「这一行开头是一个斜杠，后面只有过滤用的字」那一种情形，只在那时弹菜单。
//
// 判严是有道理的：正文里 URL、除法、分数都会出现「/」，在它们中间弹出一排插入菜单是拿
// 别人的打字当自己的快捷键。行首（可以有前导空格）才算。
func (nw *Window) noteSlashAsk(st *editor.State, req editor.CompletionRequest) {
	if st == nil || st.Buffer == nil || req.Offset <= 0 || req.Offset > st.Buffer.Len() {
		return
	}
	at, ok := nw.slashStart(st, req.Offset)
	if !ok {
		return
	}
	st.ShowCompletions(at, nw.noteInsertItems())
}

// slashStart 找 req.Offset 那一行开头那一个斜杠的字节位置。斜杠留在正文里不删：一是删了
// 就多一笔撤销（人只按了一次键），二是那一行的「/co」本身就是「我正在过滤这一排」的提示
// （Notion 与 liubai 都是这么画的）。位置给 ShowCompletions 当替换的起点，所以接下去打的
// 过滤字会跟斜杠一起被换掉。
func (nw *Window) slashStart(st *editor.State, off int) (int, bool) {
	body := st.Buffer.String()
	if off > len(body) {
		return 0, false
	}
	line := st.Buffer.Pos(off).Line
	start := st.Buffer.Offset(editor.Pos{Line: line, Col: 0})
	head := body[start:off]
	trimmed := strings.TrimLeft(head, " \t")
	slash := start + (len(head) - len(trimmed))
	if trimmed == "" || trimmed[0] != '/' {
		return 0, false
	}
	// 斜杠之后只能是不带空格的过滤串："//x" 与 "/a b" 都是人正在写的东西，不是快捷键。
	if rest := trimmed[1:]; strings.ContainsAny(rest, " \t\r\n/") {
		return 0, false
	}
	return slash, true
}

// noteSlashTyped 是「刚打下一个斜杠」那一路：那一下由 OnInput 记下（见本文件开头），到
// 这一帧斜杠已经在正文里了，拿光标的位置当 req.Offset 再问一次同一条判据。
func (nw *Window) noteSlashTyped(st *editor.State) {
	if st == nil || st.Buffer == nil {
		return
	}
	nw.noteSlashAsk(st, editor.CompletionRequest{Offset: st.Cursor()})
}

// noteInsertItems 造那一排项。Insert 就是要替换进正文的 markdown 骨架——斜杠本身被一起
// 换掉（ShowCompletions 的位置给的是那一个「/」）。Documentation 说人话：那一栏在选中的
// 项下面展开，是这一排唯一能解释「插进来长什么样」的地方。
//
// 行首那几样（标题与四种列表）在这里手写，因为它们是前缀而不是骨架：插进去之后人接着打字，
// 那一块自然就是标题。剩下的都从 noteInsertSkeletons 那一张表来——工具条上「插入」那一列
// 读同一张表，两处插进去的东西永远不会不一样。
func (nw *Window) noteInsertItems() []editor.Completion {
	a := nw.a
	items := make([]editor.Completion, 0, 32)
	for level := 1; level <= 6; level++ {
		items = append(items, editor.Completion{
			Label:         a.trf("Heading %d", level),
			Kind:          editor.CompletionKeyword,
			Insert:        strings.Repeat("#", level) + " ",
			Documentation: a.tr("A section title. It shows in the outline on the right."),
		})
	}
	items = append(items, editor.Completion{
		Label:         a.tr("Plain Text"),
		Kind:          editor.CompletionText,
		Insert:        " ",
		Documentation: a.tr("Plain prose: takes the slash away and keeps typing."),
	})
	for _, one := range []struct {
		label string
		note  string
		give  string
	}{
		{"Bulleted List", "A list of things, one per line.", "- "},
		{"Numbered List", "Steps in order. The numbers count themselves.", "1. "},
		{"Task List", "A box you can tick in the preview.", "- [ ] "},
		{"Quote", "Words you are citing, or a note to yourself.", "> "},
	} {
		items = append(items, editor.Completion{
			Label:         a.tr(one.label),
			Kind:          editor.CompletionField,
			Insert:        one.give,
			Documentation: a.tr(one.note),
		})
	}
	for _, one := range a.insertSkeletons() {
		items = append(items, editor.Completion{
			Label:         a.tr(one.label),
			Kind:          editor.CompletionSnippet,
			Insert:        one.insert,
			Documentation: a.tr(one.note),
		})
	}
	// 双链那几项的候选来自标题索引：链到谁就插 [[谁]]。同名的多篇只列一次（键是小写标题，
	// 展示用第一次解出来的那一个名字），链过去时由 Resolve 决定去不去得了——歧义它自己会说。
	for _, title := range nw.noteTitleCandidates(noteSlashLinks) {
		items = append(items, editor.Completion{
			Label:         title,
			Detail:        a.tr("Wiki link"),
			Kind:          editor.CompletionModule,
			Insert:        "[[" + title + "]]",
			Documentation: a.tr("Point at this note from here."),
		})
	}
	// 每一项都得把那个「/」也算进过滤串：ShowCompletions 拿「斜杠到光标」那几个字做 fuzzy
	// 匹配（就是 "/co" 这么一串），而它默认只比对 Label——Label 里没有斜杠，于是一个都不
	// 命中，filtered 为空就把整个菜单关掉了（shown=false）。斜杠留在正文里不删，所以这里
	// 把它补到过滤串开头，两边说的才是同一件事。
	for i := range items {
		items[i].FilterText = "/" + items[i].Label
	}
	return items
}

// noteTitleCandidates 按更新时间倒序取几个标题。索引的键是小写过的，展示要还给人原来
// 写的样子，所以拿键再解一篇出来问它的标题。
func (nw *Window) noteTitleCandidates(want int) []string {
	a := nw.a
	type fresh struct {
		title string
		at    string
	}
	got := make([]fresh, 0, len(a.noteLinks))
	seen := make(map[string]bool, len(a.noteLinks))
	for key, ids := range a.noteLinks {
		if len(ids) == 0 || seen[key] {
			continue
		}
		n, ok := a.noteLib.NoteByID(ids[0])
		if !ok || n.Title == "" {
			continue
		}
		seen[key] = true
		got = append(got, fresh{title: n.Title, at: n.Updated})
	}
	// RFC3339Nano 会抹掉纳秒末尾的零，两串「看起来一个比一个大」的文本按字节比可能反过来，
	// 所以解成时刻再比（与 notes.BuildLinks 同一条理由）。
	sort.Slice(got, func(i, j int) bool {
		before, errA := notes.ParseStamp(got[i].at)
		after, errB := notes.ParseStamp(got[j].at)
		if errA != nil || errB != nil {
			return got[i].at > got[j].at
		}
		return before.After(after)
	})
	out := make([]string, 0, want)
	for _, one := range got {
		if len(out) >= want {
			break
		}
		out = append(out, one.title)
	}
	return out
}

// noteInsertIcon 认一项该画哪个图标。认的是要插进去的那一串而不是名字：名字是翻译过的，
// 换一种语言就对不上了，而那骨架本身才是「这是什么」的证据。
func noteInsertIcon(insert string) *ui.SVG {
	switch {
	case strings.HasPrefix(insert, "#"):
		return icon.Must("heading-1")
	case strings.HasPrefix(insert, "- [ ]"):
		return icon.Must("list-checks")
	case strings.HasPrefix(insert, "1. "):
		return icon.Must("list-ordered")
	case strings.HasPrefix(insert, "- "):
		return icon.Must("list")
	case strings.HasPrefix(insert, "> "):
		return icon.Must("quote")
	case strings.HasPrefix(insert, "```"):
		return icon.Must("code")
	case strings.HasPrefix(insert, "|"):
		return icon.Must("table")
	case insert == "\n---\n":
		return icon.Must("minus")
	case strings.HasPrefix(insert, "[["):
		return icon.Must("link-2")
	default:
		return icon.Must("type")
	}
}

// noteRenderCompletions 是那一排的画法。行还是内核那一些行（m.Item 带着选中、点击与
// 无障碍角色），换掉的只有左边那一枚图标与底下的说明栏。
//
// 面板那一圈尺寸是从 editor.DefaultCompletions 抄来的：那一头是内核默认的画法，这里既然
// 自己画就得自己给，数字对不上就会在两态之间跳。
func (nw *Window) noteRenderCompletions(panel ui.Element, m *editor.CompletionMenu) {
	t := nw.themeFn()
	font := m.Font()
	lh := m.LineHeight()
	selected := m.Selected()
	panel.Style(
		style.MaxHeight(lh*9+t.Space(2)),
		style.Padding(t.Space(1)),
		style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: style.RGBA(0, 0, 0, 0.2)}),
		style.Background(style.Palette.Surface),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(1),
		style.Radius(t.Radius),
		style.MinWidth(t.Space(60)),
		style.MaxWidth(t.Space(150)),
	)
	items := m.Items()
	// 这里必须直接往当前构建上下文里画，不能包一层 panel.Children：内核把整个渲染放在
	// popover 的 ui.Dynamic 里，过滤字一变（compGen）就重跑一遍、把上一轮的子件换掉；
	// 而 panel.Children 把子件挂到 panel 自己身上，逃出了 Dynamic 的替换范围，于是每次
	// 重跑都往面板里再叠一批旧行——定高的面板把新旧两批一起压扁，点哪一行都对不上。
	//
	// 用内核自己的 ScrollView 而不是库里的 layout.ScrollArea：弹层里没有宿主给的确定高度，
	// ScrollArea 量出来只有边框那么高，整排会被压扁（行高 20 被挤成 6）。
	ui.ScrollView().Style(style.MaxHeight(lh*9 + t.Space(2) + 10)).Children(func() {
		for i, one := range items {
			if i >= noteSlashRows {
				break
			}
			// 选中那一格的高亮读信号：内核只在「过滤后的项变了」那一趟重画这一排（见
			// editor 的 compGen），方向键只推 selected——写成一次性的 if 就永远亮在第一项上。
			row := m.Item(i).Style(
				style.Gap(t.Space(2)),
				style.Direction(style.Horizontal),
				style.Align(style.Center),
				style.Padding(t.Space(0.5), t.Space(1.5)),
				style.Radius(t.Radius-2),
				style.Height(lh+2),
				style.Background(func() style.Color {
					if selected.Get() == i {
						return style.Palette.Accent.Alpha(0.18)
					}
					return style.Color{}
				}),
			)
			row.Children(func() {
				icon.View(noteInsertIcon(one.Insert)).Style(style.Shrink(0), style.TextColor(style.Palette.TextMuted), style.Height(12), style.Width(12))
				ui.Text(one.Label).Style(style.Shrink(1), style.SingleLine(true), style.TextColor(style.Palette.Text), style.FontSize(font.Size), style.Font(font.Family))
				if one.Detail != "" {
					ui.Text(one.Detail).Style(style.TextAlign(style.End), style.Grow(1), style.Shrink(1), style.SingleLine(true), style.TextColor(style.Palette.TextMuted), style.FontSize(font.Size-1))
				}
			})
		}
	})
	// 底下那一行说明跟着选中态换：同一个道理，项没变而选中变了时这一排不会重画，
	// 所以它得自己盯着 selected 那一个数。
	ui.DynamicOn(func() int { return selected.Get() }, func(s int) {
		if s < 0 || s >= len(items) || items[s].Documentation == "" {
			return
		}
		layout.Divider(layout.DividerOptions{}).Style(style.Margin(t.Space(1), 0))
		ui.Text(items[s].Documentation).Style(style.Padding(t.Space(0.5), t.Space(1.5)), style.MaxWidth(t.Space(140)), style.TextColor(style.Palette.TextMuted), style.FontSize(t.FontSize-1))
	})
}

// noteSlashRows 是那一排最多画几行，与内核默认那一份同数（它自己截到 200，但九行以外
// 就得靠滚动，而这一排的项数本来就在二十上下）。
const noteSlashRows = 200
