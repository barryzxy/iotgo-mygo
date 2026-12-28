package block

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/code"
	"github.com/barryzxy/iotgo-mygo/desktop"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/project"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReviewComment 是一条评审意见。沿用 project 那一型：线程本就由
// project.Comments 画，另立一型就得多背一次字段搬运。
type ReviewComment = project.Comment

// ReviewFile 是这次变更里的一个文件。Old 与 New 是两端全文，差异现算；
// Group 决定它在侧栏落进哪一栏，Added、Deleted 是那一行尾上的数。
type ReviewFile struct {
	Name    string
	Group   string
	Old     string
	New     string
	Added   int
	Deleted int
}

// ReviewPanelOptions 是文案，外加把正文那份差异的摆法透给 code.DiffText。
type ReviewPanelOptions struct {
	Title  string
	Files  string
	Author string
	// Approve 与 Changes 是页眉那两个动作的名字。
	Approve string
	Changes string
	// Approved 与 Requested 是按下动作后落进草稿的那句。
	Approved  string
	Requested string
	// Comments、Placeholder、Send 是评论线程那三句。
	Comments    string
	Placeholder string
	Send        string
	// Empty 是线程一条都没有时那句。
	Empty string
	// Diff 透给正文：分栏与否、要不要复用那份 DiffState 都在里面。
	Diff code.DiffTextOptions
}

// ReviewPanel 是一屏代码评审：左一栏改动文件，右一份差异，底下一条评论线程，
// 页眉再摆 Approve 与 Request changes。它返回整块与线程那颗发送按钮——
// 宿主通常要把发送留在别处，比如自己的页脚。
//
// 两个动作只把话写进宿主的 draft，不自己往线程里落一条：评论线程的版本号在
// project.Comments 手里，越过去追加只能整块重装，输入焦点与滚动就丢了。
// 预填草稿既让作者改两句再发，也不碰别人的状态。
func ReviewPanel(files []ReviewFile, picked *string, comments *[]ReviewComment, draft *string, o ReviewPanelOptions) (root, send ui.Element) {
	c := ui.Current()
	if picked == nil || comments == nil || draft == nil {
		panic("block: ReviewPanel needs a file, a thread and a draft")
	}
	if len(files) == 0 {
		panic("block: ReviewPanel needs files")
	}
	def(&o.Title, "Review changes")
	def(&o.Files, "Changed files")
	def(&o.Author, "You")
	def(&o.Approve, "Approve")
	def(&o.Changes, "Request changes")
	def(&o.Approved, "Approved.")
	def(&o.Requested, "Please take another look.")
	def(&o.Comments, "Review thread")
	def(&o.Placeholder, "Leave a comment")
	def(&o.Send, "Send")
	def(&o.Empty, "No comments yet")
	t := ui.Untrack(c.Theme)
	seen := make([]string, len(files))
	groups := map[string][]desktop.SourceItem{}
	order := []string{}
	for i, f := range files {
		if f.Name == "" || f.Added < 0 || f.Deleted < 0 {
			panic(fmt.Sprintf("block: ReviewPanel file %d needs a name and non-negative counts", i))
		}
		if slices.Contains(seen, f.Name) {
			panic(fmt.Sprintf("block: ReviewPanel file %d repeats a name", i))
		}
		seen[i] = f.Name
		head := f.Group
		if head == "" {
			head = o.Files
		}
		if _, ok := groups[head]; !ok {
			order = append(order, head)
		}
		groups[head] = append(groups[head], desktop.SourceItem{
			Name: f.Name, Icon: "file-text", Count: f.Added + f.Deleted,
		})
	}
	lists := make([]desktop.SourceGroup, len(order))
	for i, head := range order {
		lists[i] = desktop.SourceGroup{Title: head, Items: groups[head]}
	}
	if !slices.Contains(seen, *picked) {
		panic(fmt.Sprintf("block: ReviewPanel picks %q, which no file is", *picked))
	}
	// 侧栏两头都写宿主的 picked，所以这里也读它：点一行换正文靠的就是这一读。
	// 读只读在正文那一格里——侧栏与线程不跟着重建，否则点一下文件就丢一次焦点。
	pick := host(picked)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.SingleLine(true))
			kit.Muted(tally(files)).Style(s.Grow(1), s.MinWidth(0), s.FontSize(t.Rem(0.75)))
			goose := button.Button(o.Approve, button.ButtonOptions{Variant: button.ButtonSoft, Icon: "check"})
			goose.OnClick(func() {
				*draft = o.Approved
				sound.Play(sound.Send)
				kit.Log("ReviewPanel", "approve")
			})
			back := button.Button(o.Changes, button.ButtonOptions{Variant: button.ButtonDestructive, Icon: "triangle-alert"})
			back.OnClick(func() {
				*draft = o.Requested
				sound.Play(sound.Send)
				kit.Log("ReviewPanel", "changes")
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(3)), s.Align(s.Start)).Children(func() {
			desktop.SourceList(lists, picked).Style(s.Width(t.Space(30)), s.NoShrink(true))
			body := ui.Column().Style(s.Grow(1), s.MinWidth(0))
			body.Children(func() {
				// 正文要跟着 picked 换文件，而 Children 的体只跑装配那一轮。这里用 DynamicOn
				// 而不是 Dynamic：差异视图自己还要读量尺与光标，那些一并被追上去就会
				// 停不下来地重建，入场动画因此永远不会静下来。
				ui.DynamicOn(pick.Get, func(name string) {
					for _, f := range files {
						if f.Name == name {
							code.DiffText(f.Name, f.Old, f.New, o.Diff)
						}
					}
				})
			})
		})
		thread, snd := project.Comments(comments, draft, project.CommentsOptions{
			Title: o.Comments, Placeholder: o.Placeholder, Send: o.Send, Author: o.Author, Empty: o.Empty,
		})
		thread.Style(s.Width(s.Fill))
		send = snd
	})
	return root, send
}

// tally 是页眉那一句改动量：一个数说文件，两个数说行数。
func tally(files []ReviewFile) string {
	added, deleted := 0, 0
	for _, f := range files {
		added += f.Added
		deleted += f.Deleted
	}
	return fmt.Sprintf("%d file(s), +%d -%d", len(files), added, deleted)
}
