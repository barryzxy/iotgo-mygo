package form

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// longBook 是一页装不下的设置：两类各三十行，得滚一段才望见末尾那些。
func longBook() []SettingsCategory {
	one := func(id, head string) SettingsCategory {
		var items []SettingsItem
		for i := range 30 {
			items = append(items, SettingsItem{ID: fmt.Sprintf("%s-%d", id, i), Title: fmt.Sprintf("%s row %d", head, i)})
		}
		return SettingsCategory{ID: id, Title: head, Sections: []SettingsSection{{ID: id + "-s", Items: items}}}
	}
	return []SettingsCategory{one("alpha", "Alpha"), one("beta", "Beta")}
}

// 整页重装要保住滚动位：宿主推自己那一格代数信号（切语言、换数据库文件、清缓存）就会
// 把设置页重装配一轮，页面不该因此弹回顶上。判据取某一行的坐标——ScrollView 里滚出视口
// 的行仍在文本树里，HasText 会恒真，拿它断言等于没断。
func TestSettingsPageScrollSurvivesRebuild(t *testing.T) {
	category := "alpha"
	rev := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(int) {
			SettingsPage(&category, longBook(), SettingsPageOptions{})
		})
	}, 700, 420)
	settles(t, tt, "long settings")
	idle := find(t, tt, "Alpha row 20").Y
	tt.Scroll(ui.Point{X: 500, Y: 300}, 0, 260)
	settles(t, tt, "scrolled")
	rolled := find(t, tt, "Alpha row 20").Y
	if rolled >= idle-50 {
		t.Fatalf("滚轮没把页面推动：idle %v rolled %v", idle, rolled)
	}
	rev.Set(1)
	settles(t, tt, "rebuild")
	if again := find(t, tt, "Alpha row 20").Y; math.Abs(float64(again-rolled)) > 2 {
		t.Fatalf("整页重装把滚动弹回顶上：rolled %v again %v", rolled, again)
	}
}

// 每个分类记自己那一档：切到一个没看过的分类要从顶上开始，别带着长页的位跳过去；
// 切回来仍停在原来那一行。
func TestSettingsPageScrollPerCategory(t *testing.T) {
	category := "alpha"
	tt := ui.NewTester(func() {
		SettingsPage(&category, longBook(), SettingsPageOptions{})
	}, 700, 420)
	settles(t, tt, "per-category settings")
	// 两个分类各三十行、版式相同，所以「偏移为 0 时第 20 行在哪」拿 Alpha 未滚时那一个
	// 数就能当参照——Beta 还没切过去，此时它的行根本不在树上。
	before := find(t, tt, "Alpha row 20").Y
	tt.Scroll(ui.Point{X: 500, Y: 300}, 0, 260)
	settles(t, tt, "alpha scrolled")
	rolled := find(t, tt, "Alpha row 20").Y
	if rolled >= before-50 {
		t.Fatalf("滚轮没把页面推动：before %v rolled %v", before, rolled)
	}
	click(t, tt, "Beta")
	settles(t, tt, "beta shown")
	if got := find(t, tt, "Beta row 20").Y; math.Abs(float64(got-before)) > 2 {
		t.Errorf("换分类带着旧偏移跳了过来：Beta row 20 在 %v，顶上应是 %v", got, before)
	}
	click(t, tt, "Alpha")
	settles(t, tt, "back to alpha")
	if got := find(t, tt, "Alpha row 20").Y; math.Abs(float64(got-rolled)) > 2 {
		t.Errorf("切回 Alpha 没停在原来那一行：%v，want %v", got, rolled)
	}
}

// 搜索框里敲的字要活得过一轮重装：切一次语言把整页重装，不该把人从自己刚搜出来的
// 那几行里踢出去。重装后仍显示结果标题（而不是整个分类的三十行）就是字还在。
func TestSettingsPageQuerySurvivesRebuild(t *testing.T) {
	category := "alpha"
	rev := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(int) {
			SettingsPage(&category, longBook(), SettingsPageOptions{})
		})
	}, 700, 420)
	settles(t, tt, "query settings")
	tt.Key(0, ui.KeyTab)
	tt.Type("row 7")
	settles(t, tt, "searched")
	find(t, tt, "Results")
	rev.Set(1)
	settles(t, tt, "rebuild after search")
	find(t, tt, "Results")
}
