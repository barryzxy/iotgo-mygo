package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestAutoRenderIsQuiet 逐包走完示例页时，1.0 的巡检不该在**本库**的装配体里
// 报出两类问题：
//
//   - 读了一次就再也不会跟的信号：主题、校验读数这类起手快照，等于宿主的信号
//     在件里冻住，真窗口里表现为「换了主题洗不掉」「数字停在第一帧」；
//   - 装配体里写信号：订阅它的人跟不上这一笔，真窗口里表现为「采集一来整页重来」。
//
// 第三类「首轮没读到信号的 Watch/Effect」不在这里断言：样例页是按导出件的签名
// 自动造参摆上 stage 的，凡是收 func() T 的字段都喂了常量 getter，于是
// AnimateTo/AnimateColorTo 的常目标、Watch 的常 prop 全成了「首轮读不到信号」。
// 那是造参的产物，不是件的缺陷——同一个件在宿主手里拿到的是真信号。要看这类报告
// 就开真窗口的开发者工具，它的 Issues 页只列真实装配体。
//
// 报来的路径有**两种形**，判归属得都认：默认编译下是绝对源文件路径
// （Z:/…/iotgo-mygo/overlay/x.go:47），带着 `GOFLAGS=-trimpath` 编时是模块相对路径
// （github.com/barryzxy/iotgo-mygo/overlay/x.go）。早先只比绝对那一把，本机（GOFLAGS 里
// 就带着 -trimpath）于是两条断言始终空转——它上面那段注释记的正是反方向的同一件事：
// 前缀写成模块路径、而报来的是绝对路径时，两边永不相交。MyGo 自己的件（编辑器、
// markdown）不在本模块里：默认编译落在 pkg/mod 的绝对路径下，-trimpath 下另成一座
// 模块路径，两种形都天然被排除。
func TestAutoRenderIsQuiet(t *testing.T) {
	a := newApp()
	if len(a.items) == 0 {
		t.Fatal("注册表里没有可自动渲染的导出件，生成物大概是空的")
	}
	tt := ui.NewTester(a.view, 1280, 860)
	// 与 TestAutoRenderSurvives 同一套走法：逐包切换，每包留几帧收敛。
	for nav := 1; nav <= len(a.pkgs); nav++ {
		a.nav = nav
		a.bump()
		for settle := 0; settle < 12; settle++ {
			tt.Frame()
		}
	}
	abs, mod := moduleRoots(t)
	ours := func(at string) bool { return oursAt(at, abs, mod) }
	// 自检：拿本文件自己的 runtime.Caller 路径当尺子，量一下前缀判不判得中。
	// 这一发不是凑数：先前就是拿模块路径当绝对路径的前缀，两边永不相交，
	// 下面两条断言空转了很久也没人发现。
	if _, here, _, _ := runtime.Caller(0); !ours(here) {
		t.Fatalf("本模块的两把前缀（%q / %q）都判不出本文件 %q 的归属，ours 又在空转", abs, mod, here)
	}
	for _, at := range tt.Untracked() {
		if ours(at) {
			t.Errorf("装配体里读了一次就再也不会跟的信号：%s", at)
		}
	}
	for _, at := range tt.OwnedWrites() {
		if ours(at) {
			t.Errorf("装配体里写了信号：%s", at)
		}
	}
}

// oursAt 判一条巡检报告的源文件路径属不属于本库。abs 是本模块目录（默认编译报的那形），
// mod 是 go.mod 里的模块路径（-trimpath 报的那形）。两把都得比：少一把就在那一种编译下
// 静默空转，而空转与「查干净了」在输出上长得一模一样。
func oursAt(at, abs, mod string) bool {
	at = strings.ToLower(filepath.ToSlash(at))
	return strings.HasPrefix(at, strings.ToLower(abs)) || strings.HasPrefix(at, strings.ToLower(mod))
}

// moduleRoots 从工作目录（测试跑在 examples/demo）往上找到放 go.mod 的那一层，回两把
// 前缀：带斜杠结尾的绝对目录，与同一份 go.mod 里那条 module 路径补上斜杠。
func moduleRoots(t *testing.T) (abs, mod string) {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("取工作目录：%v", err)
	}
	for {
		raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
					return filepath.ToSlash(dir) + "/", strings.Trim(strings.TrimSpace(rest), `"`) + "/"
				}
			}
			t.Fatalf("%s 下的 go.mod 没有 module 行，判不了 -trimpath 那一形的归属", filepath.ToSlash(dir))
		}
		up := filepath.Dir(dir)
		if up == dir {
			t.Fatal("往上找不到 go.mod，判不了巡检报告的归属")
		}
		dir = up
	}
}

// TestQuietAttributionSeesBothPathForms 守 oursAt 自己：本库的两种形都要认下，别的模块都不得认。
//
// 第二种形不靠换编译 flags 造——把本文件的两套写法从同一个 runtime.Caller 路径拼出来再喂，
// 于是同一台机器上两条分支都被量到。少认一把，TestAutoRenderIsQuiet 就在那种编译下白跑，
// 而那正是上面那段注释记着的旧事故。
func TestQuietAttributionSeesBothPathForms(t *testing.T) {
	abs, mod := moduleRoots(t)
	_, here, _, _ := runtime.Caller(0)
	here = filepath.ToSlash(here)
	rel, ok := strings.CutPrefix(here, abs)
	if !ok {
		// -trimpath 下 here 本来就是模块相对形，绝对那把反而比不中。
		rel = strings.TrimPrefix(here, mod)
	}
	ours, theirs := abs+rel, mod+rel
	if !oursAt(ours, abs, mod) || !oursAt(theirs, abs, mod) {
		t.Fatalf("两种形没都认下：绝对 %q / 模块 %q", ours, theirs)
	}
	for _, notOurs := range []string{
		"github.com/egoist/mygo/ui/tester.go",
		"c:/go/pkg/mod/github.com/egoist/mygo@v1.0.0/ui/tester.go",
	} {
		if oursAt(notOurs, abs, mod) {
			t.Errorf("把内核的件判成了本库：%q", notOurs)
		}
	}
}
