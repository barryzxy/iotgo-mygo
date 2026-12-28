package block

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// hunk 是两个改动文件与一条既有评论：正文够 code.DiffText 画出增删。
func hunk() ([]ReviewFile, []ReviewComment) {
	return []ReviewFile{
		{Name: "main.go", Group: "Go", Old: "package main\n", New: "package main\n\nfunc main() {}\n", Added: 2, Deleted: 0},
		{Name: "README.md", Group: "Docs", Old: "# Old\n", New: "# New\n", Added: 1, Deleted: 1},
	}, []ReviewComment{{Author: "Lin", Text: "Left one brace out.", When: "2h"}}
}

// 侧栏两头都写宿主的 picked：点一行换的是正文，断的是宿主那个名字。
func TestReviewPanelSwitchesFile(t *testing.T) {
	files, comments := hunk()
	picked, draft := "main.go", ""
	tt := uitest.Open(t, uitest.Padded(func() {
		ReviewPanel(files, &picked, &comments, &draft, ReviewPanelOptions{})
	}), 900, 620)
	uitest.Click(t, tt, "README.md")
	tt.Advance(20 * time.Millisecond)
	if picked != "README.md" {
		t.Errorf("picked = %q，想要 README.md", picked)
	}
	// 分栏开关是正文那份差异自带的：换一个文件就再来一套，而不是叠两套。
	if got := countTexts(tt, "Split"); got != 1 {
		t.Errorf("屏上有 %d 套分栏开关，想要 1", got)
	}
	uitest.Rests(t, tt, "ReviewPanel file")
}

// 两个动作只把话放进草稿：线程的版本号在别人手里，越过去追加只能整块重装。
func TestReviewPanelDraftsVerdict(t *testing.T) {
	files, comments := hunk()
	before := len(comments)
	picked, draft := "main.go", ""
	tt := uitest.Open(t, uitest.Padded(func() {
		_, send := ReviewPanel(files, &picked, &comments, &draft, ReviewPanelOptions{})
		_ = send
	}), 900, 620)
	if !tt.HasExactText("Send") {
		t.Errorf("线程那颗发送按钮没上屏：%q", tt.Texts())
	}
	uitest.Click(t, tt, "Approve")
	if draft != "Approved." {
		t.Errorf("draft = %q，想要那句批准", draft)
	}
	if len(comments) != before {
		t.Errorf("动作自己往线程里落了一条：%v", comments)
	}
	// 那句话只在输入框里读得见：多一处就是块替作者把评论发出去了。
	if got := countTexts(tt, "Approved."); got != 1 {
		t.Errorf("屏上有 %d 处那句话，想要输入框里那 1 处", got)
	}
	uitest.Click(t, tt, "Request changes")
	if draft != "Please take another look." {
		t.Errorf("draft = %q，想要那句退回", draft)
	}
	uitest.Rests(t, tt, "ReviewPanel draft")
}

// 既有评论照原样上屏，页眉那一句报的是全表改动量。
func TestReviewPanelShowsThread(t *testing.T) {
	files, comments := hunk()
	picked, draft := "main.go", ""
	tt := uitest.Open(t, uitest.Padded(func() {
		ReviewPanel(files, &picked, &comments, &draft, ReviewPanelOptions{})
	}), 900, 620)
	if !tt.HasExactText("Left one brace out.") {
		t.Errorf("既有评论没上屏：%q", tt.Texts())
	}
	if !tt.HasExactText("2 file(s), +3 -1") {
		t.Errorf("页眉那句改动量不对：%q", tt.Texts())
	}
	uitest.Rests(t, tt, "ReviewPanel thread")
}

// 选中的文件名得真的存在于这批文件里，否则侧栏连当前项都没有。
func TestReviewPanelNeedsKnownFile(t *testing.T) {
	files, comments := hunk()
	picked, draft := "gone.go", ""
	uitest.Panics(t, `block: ReviewPanel picks "gone.go", which no file is`, func() {
		ui.Render(func() {
			ReviewPanel(files, &picked, &comments, &draft, ReviewPanelOptions{})
		}, 900, 620, 1)
	})
}

// countTexts 数屏上恰好等于 want 的那些文字。
func countTexts(tt *ui.Tester, want string) int {
	n := 0
	for _, text := range tt.Texts() {
		if text == want {
			n++
		}
	}
	return n
}
