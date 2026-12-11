package notes

import (
	"strings"
	"testing"
)

// snippetTestLabels 是测试用的一行名。真的名字由 internal/app 按界面语言递进来，
// 算式这边只认「有名就写这一行」。
func snippetTestLabels() SnippetLabels {
	return SnippetLabels{Time: "抄下于", Place: "抄自", Profile: "配置档", Note: "备注"}
}

func snippetTestMeta() SnippetMeta {
	return SnippetMeta{
		Labels:  snippetTestLabels(),
		Time:    "2026-11-24 15:04",
		Place:   "ssh root@10.0.0.5:22",
		Profile: "边缘节点",
		Note:    "密码每 90 天轮转",
	}
}

// TestSnippetTitleTakesTheFirstSaidLine 钉标题取的是第一句有字的那一行：屏幕上的复制
// 件常以空行或带着一串空格的提示符开头，取到那一行就成了一个看不见的标题。
func TestSnippetTitleTakesTheFirstSaidLine(t *testing.T) {
	cases := []struct{ in, want string }{
		{"uptime\n 15:04 up 3 days", "uptime"},
		{"\r\n  docker ps  \r\nCONTAINER ID", "docker ps"},
		{"$ ssh web-1\npermission denied", "$ ssh web-1"},
		{"", ""},
		{"   \n\n \n", ""},
		{"\r\n", ""},
		{strings.Repeat("x", MaxSnippetTitle) + " ", strings.Repeat("x", MaxSnippetTitle)},
		// 正好砍在一个空格上时尾巴要再 trim 一次，否则标题看着像没写完。
		{strings.Repeat("x", MaxSnippetTitle-1) + " y", strings.Repeat("x", MaxSnippetTitle-1) + snippetEllipsis},
	}
	for _, one := range cases {
		if got := SnippetTitle(one.in); got != one.want {
			t.Errorf("SnippetTitle(%q) = %q，想要 %q", one.in, got, one.want)
		}
	}
}

// TestSnippetTitleCountsCharacters 钉截断按字符走：中文一行按字节切会把末尾那个字
// 砍成半个，而那半个以替换符的样子留在标题里，导出成文件名时还要再洗一遍。
func TestSnippetTitleCountsCharacters(t *testing.T) {
	got := SnippetTitle(strings.Repeat("记", MaxSnippetTitle+40))
	if len([]rune(got)) != MaxSnippetTitle+1 { // 截出来的 80 个加一个省略号
		t.Fatalf("超长中文标题截成了 %d 个字符：%q", len([]rune(got)), got)
	}
	if strings.Contains(got, "\ufffd") {
		t.Fatalf("标题里留下了半个字：%q", got)
	}
	if !strings.HasSuffix(got, snippetEllipsis) {
		t.Errorf("截过就得留一个记号，got %q", got)
	}
}

// TestSnippetBodyWritesTheRowsItWasTold 钉三档都勾上时正文的整串形状：四行元信息、
// 一个空行、一个把选中那段原样包住的围栏，末尾一个换行。
func TestSnippetBodyWritesTheRowsItWasTold(t *testing.T) {
	got := SnippetBody("uptime\n 15:04:02 up 3 days\n", snippetTestMeta(),
		SnippetWant{Time: true, Place: true, Profile: true})
	want := "- **抄下于** 2026-11-24 15:04\n" +
		"- **抄自** ssh root@10.0.0.5:22\n" +
		"- **配置档** 边缘节点\n" +
		"- **备注** 密码每 90 天轮转\n\n" +
		"```\nuptime\n 15:04:02 up 3 days\n```\n"
	if got != want {
		t.Errorf("正文写成了：\n%q\n想要：\n%q", got, want)
	}
}

// TestSnippetBodyDropsRowsItCannotFill 钉两件事：没勾的那一行不出现，勾了但没有值
// 的那一行也不出现——本机 Shell 没有地址、没选配置档的会话没有名字，写一行空白的
// 「抄自」比不写更让人以为是软件出了错。
func TestSnippetBodyDropsRowsItCannotFill(t *testing.T) {
	meta := snippetTestMeta()
	meta.Place = ""
	got := SnippetBody("ls\n", meta, SnippetWant{Time: true, Place: true, Profile: true})
	if strings.Contains(got, "抄自") {
		t.Errorf("没有值的一行还是写进了正文：%q", got)
	}
	if !strings.Contains(got, "- **配置档** 边缘节点") {
		t.Errorf("有值的一行反倒没了：%q", got)
	}
	// 三档全不勾就只剩围栏本身：这一档一行都不该有。
	off := SnippetBody("ls\n", meta, SnippetWant{})
	if off != "```\nls\n```\n" {
		t.Errorf("全不勾时正文是 %q，想要只有那一个围栏", off)
	}
	// 配置档那一档管两行：名字与备注一起跟它走。
	profile := SnippetBody("ls\n", meta, SnippetWant{Time: true, Place: true})
	if strings.Contains(profile, "配置档") || strings.Contains(profile, "备注") {
		t.Errorf("没勾配置档还是写了两行：%q", profile)
	}
}

// TestSnippetFenceOutranksBackticks 钉围栏的格子数：抄的常常是 shell 里的一条命令或
// 一段 markdown，里面就带着 ```。格子数不够，闭栏就把里面那段提前闭上，后半截被当成
// 普通文字重排。
func TestSnippetFenceOutranksBackticks(t *testing.T) {
	cases := []struct {
		in   string
		tick int
	}{
		{"ls -l\n", 3},
		// 一串两个反引号是 shell 的命令替换，够不上三格的栏。
		{"echo `date`\n", 3},
		{"```go\npackage main\n```\n", 4},
		{"````` 五个 `` 起步\n", 6},
		{"a````b\n", 5},
	}
	for _, one := range cases {
		got := SnippetBody(one.in, SnippetMeta{}, SnippetWant{})
		fence := strings.Repeat("`", one.tick)
		want := fence + "\n" + strings.TrimRight(one.in, "\n") + "\n" + fence + "\n"
		if got != want {
			t.Errorf("%q 的围栏要 %d 格：\ngot %q\nwant %q", one.in, one.tick, got, want)
		}
	}
}

// TestSnippetBodyKeepsLinesWithoutReturns 钉换行统一成 \n：选一段跨两行的东西，内核
// 递出来的是 \r\n，原样进围栏就在每行末尾留下一个看不见的 \r，而它在 markdown 里是
// 硬换行、在 diff 里是每一行都变了。
func TestSnippetBodyKeepsLinesWithoutReturns(t *testing.T) {
	got := SnippetBody("first\r\nsecond\rthird\r\n", snippetTestMeta(), SnippetWant{Time: true})
	if strings.Contains(got, "\r") {
		t.Fatalf("正文里还留着回车：%q", got)
	}
	if !strings.Contains(got, "first\nsecond\nthird\n") {
		t.Errorf("三行没有都留住：%q", got)
	}
	// 末尾多余的空行不进围栏：那会让预览里多出一段空代码。
	if strings.HasSuffix(got, "\n\n```\n") {
		t.Errorf("结尾的空行被包进了围栏：%q", got)
	}
}

// TestSnippetNoteStaysOnOneLine 钉备注只留一行：备注可以是人写的三句话，而元信息
// 那一档一行一句，塞进整段就多出一段没有围栏包着的文字，读的人分不清哪句是备注。
func TestSnippetNoteStaysOnOneLine(t *testing.T) {
	meta := snippetTestMeta()
	meta.Note = "生产 DBA 联系人\n每周二凌晨重启"
	got := SnippetBody("ls\n", meta, SnippetWant{Profile: true})
	want := "- **配置档** 边缘节点\n- **备注** 生产 DBA 联系人 每周二凌晨重启\n"
	if !strings.Contains(got, want) {
		t.Errorf("备注那一段没压成一行：\n%q", got)
	}
}

// TestSnippetBodyWithoutTextWritesNoFence 钉人在框里把字删干净时不写空围栏：一个空
// 代码块看着像「抄到了东西但看不见」，而那时候什么都还没抄。
func TestSnippetBodyWithoutTextWritesNoFence(t *testing.T) {
	got := SnippetBody("  \n\n", snippetTestMeta(), SnippetWant{Place: true})
	if strings.Contains(got, "`") {
		t.Errorf("一个字都没有还是写了围栏：%q", got)
	}
	if got != "- **抄自** ssh root@10.0.0.5:22" {
		t.Errorf("剩下的那几行元信息不在了：%q", got)
	}
}
