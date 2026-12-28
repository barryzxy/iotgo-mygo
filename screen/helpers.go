package screen

// def 填默认文案：Options 里的空串是「宿主没说话」，不是「要说空话」。
// 界面文字默认英文（与本库其余包同一条口径），宿主递 T() 就换过来。
//
// 与 block 那一份同形：跨包撑开别人的私有助手不如各留各的，库内每个包各存
// 一份小助手本就是现有口径。
func def(to *string, by string) {
	if *to == "" {
		*to = by
	}
}

// pos 把「没填」换成一格该占的列数：0 与负数都按一格算，比在每处调用点补 if 干净。
func pos(v, by int) int {
	if v <= 0 {
		return by
	}
	return v
}
