package main

import (
	"regexp"
	"strconv"
	"strings"
)

// 本文件管「Options 的文案字段留空之后怎么办」。
//
// 库里几百个件把 Options 的字符串字段当格式模板用（agent.CostMeter 的 Used 默认
// "%.0f%% used"，画的时候 fmt.Sprintf(o.Used, share*100)）：反射塞进去的 "Gamma"
// 一个动词都没有，多出来的实参就挂在尾巴上变成 Gamma%!(EXTRA float64=…)，满屏卡片
// 看着像坏了。留零值让件走自己的 def() 默认串（见 seed.go 的 blankString）是正解，
// 因为默认串与实参个数天然对齐。
//
// 少数件的文案是必填的，留空直接报 "needs a label" 一类。这里按造参时记下的路径把
// 报错点名的那几位点亮回去。判据只有「报错里出现了这个字段名」这一个整词匹配，不做
// 前缀匹配也不乱猜同义词：data.Matrix 报 "needs rows, columns and marks"，按词头匹
// 配会把格式模板字段 Mark 点亮，卡片立刻又开始吐 %!(EXTRA)——宁可让它留在未渲染。

// cueWords 是「这里少了段文案」的信号词组。只有报了这类话的件才值得回填空缺文案：
// "bands must rise above zero"、nil 指针一类的报错与留空无关，点亮字段只会白重画一轮。
var cueWords = map[string]bool{
	"needs": true, "need": true, "requires": true, "require": true,
	"missing": true, "empty": true, "without": true, "want": true, "must": true,
}

// wordRe 把报错切成词元；只认 ASCII 词，中文提示语混在里面也不干扰。
var wordRe = regexp.MustCompile(`[A-Za-z][A-Za-z0-9]*`)

// learnBlank 把一次「因为留空而炸」变成下一轮的正确造法：在留空过的字段里点亮那些
// 被报错点名的。一个都没点亮，说明这次的报错与留空无关，交回 stage 记成未渲染。
func (a *App) learnBlank(key, why string) bool {
	paths := a.blankPaths[key]
	if len(paths) == 0 {
		return false
	}
	tokens := map[string]bool{}
	cue := false
	for _, w := range wordRe.FindAllString(why, -1) {
		w = strings.ToLower(w)
		tokens[w] = true
		if cueWords[w] {
			cue = true
		}
	}
	if !cue {
		return false
	}
	if a.filled[key] == nil {
		a.filled[key] = map[string]bool{}
	}
	lit := 0
	for _, p := range paths {
		if a.filled[key][p] {
			continue // 点亮过还是炸，那一位不是这次的原因。
		}
		for _, w := range parts(lastSeg(p)) {
			if tokens[w] {
				a.filled[key][p] = true
				lit++
				break
			}
		}
	}
	if lit == 0 {
		return false
	}
	a.note(key + "：学到 " + strconv.Itoa(lit) + " 个文案字段不许留空")
	return true
}
