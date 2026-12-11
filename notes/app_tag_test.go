package notes

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestAppTagRoundTrip 钉来源标签那一路的编解码：app 名可能带空格、中文、甚至标签的
// 分隔符，解出来必须是同一句。解不出来就整条认不出（宁可少一个 pill，也不指错来源）。
func TestAppTagRoundTrip(t *testing.T) {
	for _, name := range []string{"modbus", "mod sim", "串口助手", "{@App:套娃@}", "a%b", "c/d"} {
		tag := EncodeAppTag(name)
		if !IsStructuralTag(tag) {
			t.Errorf("来源串要算结构串：%q", tag)
		}
		if got, ok := ParseAppTag(tag); !ok || got != name {
			t.Errorf("绕一圈变成了 (%q, %v)", got, ok)
		}
		// 结构串不是合法的普通标签：人在标签框里打出来的那句 `{@App:x}` 不该被当成来源。
		if err := ValidPlainTag(tag); err == nil {
			t.Errorf("%q 要走普通标签那条路", tag)
		}
	}
	for _, tag := range []string{"{@App:}", "{@App:x", "{@app:x@}", "{@App:%zz@}"} {
		if _, ok := ParseAppTag(tag); ok {
			t.Errorf("坏串要认不出：%q", tag)
		}
	}
}

// TestNormalizeTagsKeepsOneSource 钉一篇只有一个来源：同名的重复丢掉，第二个不同的名字
// 也丢掉——那一句是这篇刚被建出来时的来路，不该被后来者改写。
func TestNormalizeTagsKeepsOneSource(t *testing.T) {
	got := NormalizeTags([]string{EncodeAppTag("modbus"), "运维", EncodeAppTag("modbus"), EncodeAppTag("modsim")})
	want := []string{EncodeAppTag("modbus"), "运维"}
	if !slices.Equal(got, want) {
		t.Fatalf("来源没去重：\n got %#v\nwant %#v", got, want)
	}
	if AppTagOf(got) != "modbus" {
		t.Fatalf("保留的该是第一个来源：%q", AppTagOf(got))
	}
	// 假结构串两头都不是：留着就是删不掉的垃圾 pill。
	if out := NormalizeTags([]string{"{@App:bad", "正常"}); !slices.Equal(out, []string{"正常"}) {
		t.Fatalf("假来源串没被丢掉：%#v", out)
	}
}

// TestReconcileKeepsSources 钉来源标签只刷新不丢弃：ReconcileTags 拿的是本 app 的机器
// 与分组名单，它对「另一个 app 存不存在」没有发言权——删掉就是替别人改写来路。
func TestReconcileKeepsSources(t *testing.T) {
	tags := []string{EncodeAppTag("modsim"), EncodeHostTag(HostRef{ID: "gone"}), "运维"}
	out, dropped := ReconcileTags(tags, []HostRef{{ID: "other"}}, nil)
	if dropped != 1 {
		t.Fatalf("只该丢那台不在名单里的机器：%d", dropped)
	}
	if AppTagOf(out) != "modsim" {
		t.Fatalf("来源被丢了：%#v", out)
	}
	if !slices.Contains(out, "运维") {
		t.Fatalf("普通标签要原样留下：%#v", out)
	}
	// 同一个来源重复出现时只留一份（与 NormalizeTags 同口径）。
	again, _ := ReconcileTags([]string{EncodeAppTag("a"), EncodeAppTag("b")}, nil, nil)
	if len(again) != 1 || AppTagOf(again) != "a" {
		t.Fatalf("一篇只能有一个来源：%#v", again)
	}
}

// TestAppSources 钉筛选条上那一串：出现过的来源、去重、按名字排——每次重画换一个顺序
// 会让人点不准那个下拉。
func TestAppSources(t *testing.T) {
	lib := Library{
		Version: Version,
		Notes: []Note{
			{ID: "1", Title: "一", Tags: []string{EncodeAppTag("modsim")}, Order: 0},
			{ID: "2", Title: "二", Tags: []string{EncodeAppTag("modbus")}, Order: 1},
			{ID: "3", Title: "三", Tags: []string{EncodeAppTag("modsim")}, Order: 2},
			{ID: "4", Title: "四", Order: 3}, // 从文件管理器丢进来的那一篇没有来源
		},
	}
	got := AppSources(lib)
	if want := []string{"modbus", "modsim"}; !slices.Equal(got, want) {
		t.Fatalf("来源名单不对：%#v", got)
	}
	if HasAppTag(lib.Notes[3].Tags) {
		t.Fatal("没有来源的一篇不该被认成有来源")
	}
}

// TestSetAppSource 钉那一句「编辑别人的笔记不加标签、不改来源」。
func TestSetAppSource(t *testing.T) {
	now := time.Date(2026, 11, 24, 8, 0, 0, 0, time.UTC)
	lib, one := NewNote(Library{Version: Version}, "", now)
	withTag := SetAppSource(lib, one.ID, "modbus", now)
	if AppTagOf(withTag.Notes[0].Tags) != "modbus" {
		t.Fatalf("新建的一篇要写上来源：%#v", withTag.Notes[0])
	}
	// 再来一次（另一个 app 编辑这一篇）：来源不动，Updated 也不动。
	kept := SetAppSource(withTag, one.ID, "modsim", now.Add(time.Hour))
	if !slices.Equal(kept.Notes[0].Tags, withTag.Notes[0].Tags) {
		t.Fatalf("来源被改写了：%#v", kept.Notes[0].Tags)
	}
	if kept.Notes[0].Updated != withTag.Notes[0].Updated {
		t.Fatal("没改任何东西的一篇不该被刷时间")
	}
	// 已有的普通标签不能被挤掉，名字为空时整本不动。
	mixed := SetAppSource(SetTags(lib, one.ID, []string{"运维"}, now), one.ID, "modbus", now)
	if !slices.Contains(mixed.Notes[0].Tags, "运维") {
		t.Fatalf("普通标签被挤掉了：%#v", mixed.Notes[0].Tags)
	}
	if none := SetAppSource(lib, one.ID, "", now); !slices.Equal(none.Notes[0].Tags, lib.Notes[0].Tags) {
		t.Fatal("没有名字时不该动标签")
	}
	// 结构串的字段编码不能让标签里的分隔符被内容假扮：这一条与 host 同口径。
	if strings.Contains(EncodeAppTag("a@}b"), "@}@{") {
		t.Fatal("编码没把分隔符转义掉")
	}
}
