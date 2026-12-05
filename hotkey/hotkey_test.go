package hotkey

import "testing"

// "++" 是加号键而不是两个分隔符；这是 splitKeys 存在的理由。
func TestSplitKeysPlusIsAKey(t *testing.T) {
	got := splitKeys("++")
	if len(got) != 1 || got[0] != "plus" {
		t.Errorf("splitKeys(\"++\") = %v，期望 [plus]", got)
	}
	if got := splitKeys(" mod + shift + k "); len(got) != 3 {
		t.Errorf("splitKeys 去空白后应得 3 段，实得 %v", got)
	}
}
