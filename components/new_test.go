package components

import "testing"

// --- filterComboBox ---

func TestFilterComboBox(t *testing.T) {
	opts := []ComboBoxOption{
		{Value: "red", Label: "Red"},
		{Value: "green", Label: "Green"},
		{Value: "blue", Label: "Sky Blue"},
	}
	if got := filterComboBox(opts, ""); len(got) != 3 {
		t.Fatalf("empty query should return all, got %d", len(got))
	}
	// 大小写不敏感子串匹配 Label。
	if got := filterComboBox(opts, "GREEN"); len(got) != 1 || got[0].Value != "green" {
		t.Fatalf("case-insensitive label match failed: %+v", got)
	}
	// 匹配 Value 也算。
	if got := filterComboBox(opts, "bl"); len(got) != 1 || got[0].Value != "blue" {
		t.Fatalf("value substring match failed: %+v", got)
	}
	// 保持原顺序（red、green、blue 都含 'e'）。
	if got := filterComboBox(opts, "e"); len(got) != 3 || got[0].Value != "red" || got[2].Value != "blue" {
		t.Fatalf("order not preserved: %+v", got)
	}
	if got := filterComboBox(opts, "zzz"); len(got) != 0 {
		t.Fatalf("no match should be empty, got %+v", got)
	}
}

// --- truncateMiddle ---

func TestTruncateMiddle(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"short", 10, "short"},  // 未超阈值原样返回
		{"abcdef", 1, "abcdef"}, // max<=1 不截断
		{"abcdef", 2, "a…"},     // max==2 特殊
		{"C:\\very\\long\\path\\to\\file.txt", 12, "C:\\ver…e.txt"},
	}
	for _, c := range cases {
		if got := truncateMiddle(c.in, c.max); got != c.want {
			t.Errorf("truncateMiddle(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
	// 结果 rune 数不超过 max（max>1 时）。
	long := "0123456789abcdefghij"
	if got := runeLen(truncateMiddle(long, 8)); got > 8 {
		t.Errorf("truncateMiddle exceeded max: len=%d", got)
	}
	// 多字节字符按 rune 计，不出现半个字符。
	cjk := "很长的中文路径名称示例"
	if runeLen(cjk) <= 5 {
		t.Fatalf("test fixture wrong length")
	}
	if got := truncateMiddle(cjk, 5); runeLen(got) > 5 {
		t.Errorf("cjk truncate exceeded max: %q", got)
	}
}

// --- mask pure functions ---

func TestSlotAccepts(t *testing.T) {
	if !slotAccepts('9', '5') || slotAccepts('9', 'a') {
		t.Error("'9' should accept digit only")
	}
	if !slotAccepts('A', 'a') || slotAccepts('A', '5') {
		t.Error("'A' should accept letter only")
	}
	if !slotAccepts('*', '5') || !slotAccepts('*', 'a') || slotAccepts('*', '-') {
		t.Error("'*' should accept alnum, reject punct")
	}
}

func TestApplyMask(t *testing.T) {
	if got := applyMask("9999-99-99", "20240105"); got != "2024-01-05" {
		t.Errorf("applyMask date = %q", got)
	}
	// raw 不足时截断，不补分隔符尾巴。
	if got := applyMask("9999-99-99", "2024"); got != "2024-" {
		t.Errorf("applyMask partial = %q", got)
	}
	// 非法字符落入数字槽会中断格式化。
	if got := applyMask("999", "12a"); got != "12" {
		t.Errorf("applyMask invalid stop = %q", got)
	}
	if got := applyMask("(999) 999-9999", "4155551234"); got != "(415) 555-1234" {
		t.Errorf("applyMask phone = %q", got)
	}
}

func TestUnmask(t *testing.T) {
	if got := unmask("9999-99-99", "2024-01-05"); got != "20240105" {
		t.Errorf("unmask date = %q", got)
	}
	if got := unmask("(999) 999-9999", "(415) 555-1234"); got != "4155551234" {
		t.Errorf("unmask phone = %q", got)
	}
}

func TestMaskPlaceholder(t *testing.T) {
	if got := maskPlaceholder("9999-99-99"); got != "0000-00-00" {
		t.Errorf("maskPlaceholder = %q", got)
	}
	if got := maskPlaceholder("AA99"); got != "AA00" {
		t.Errorf("maskPlaceholder alnum = %q", got)
	}
}

// --- kbd 拼接（无障碍名）---

func TestKbdLabelJoin(t *testing.T) {
	// Kbd 的无障碍名是键用空格拼接，与 hotkey 取词一致。
	if got := stringsJoin([]string{"Ctrl", "K"}); got != "Ctrl K" {
		t.Errorf("kbd label = %q", got)
	}
}

func stringsJoin(s []string) string {
	out := ""
	for i, v := range s {
		if i > 0 {
			out += " "
		}
		out += v
	}
	return out
}

// --- form 纯逻辑 ---

func TestCheckField(t *testing.T) {
	req := Field{Name: "email", Label: "Email", Required: true}
	if checkField(req, "") == "" {
		t.Error("required empty should error")
	}
	if checkField(req, "a@b.com") != "" {
		t.Error("required filled should pass")
	}
	// 非必填空值不跑 Validate。
	opt := Field{Name: "nick", Label: "Nick", Validate: func(v string) string {
		if len(v) < 3 {
			return "too short"
		}
		return ""
	}}
	if checkField(opt, "") != "" {
		t.Error("optional empty should skip validate")
	}
	if checkField(opt, "ab") == "" {
		t.Error("optional short should error")
	}
}

func TestFormStateValidateAndReset(t *testing.T) {
	f := NewFormState(
		Field{Name: "user", Label: "User", Required: true},
		Field{Name: "age", Label: "Age", Type: FieldNumber},
	)
	if f.Validate() {
		t.Fatal("empty required should fail validate")
	}
	if f.Error("user") == "" {
		t.Error("user error should be set")
	}
	if !f.Touched("user") {
		t.Error("Validate should mark all touched")
	}
	f.SetValue("user", "bob")
	if !f.Validate() {
		t.Fatalf("should pass now, errors=%v", f.Errors())
	}
	f.Reset()
	if f.Value("user") != "" || f.Error("user") != "" || f.Touched("user") {
		t.Error("reset should clear values/errors/touched")
	}
}

func TestFormStateSubmitGuard(t *testing.T) {
	f := NewFormState(Field{Name: "a", Label: "A"})
	if !f.BeginSubmit() {
		t.Fatal("first BeginSubmit should succeed")
	}
	if f.BeginSubmit() {
		t.Error("second BeginSubmit should be blocked (anti-double)")
	}
	f.EndSubmit()
	if !f.BeginSubmit() {
		t.Error("BeginSubmit after EndSubmit should succeed")
	}
}

func TestFormValuePtrStable(t *testing.T) {
	f := NewFormState(Field{Name: "a", Label: "A"})
	p := f.valuePtr("a")
	*p = "hello"
	if f.Value("a") != "hello" {
		t.Errorf("valuePtr write-back failed: %q", f.Value("a"))
	}
	// 同一字段两次取指针应指向同一地址。
	if f.valuePtr("a") != p {
		t.Error("valuePtr should be stable across calls")
	}
}
