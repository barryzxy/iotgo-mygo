package components

import "strings"

// FieldType 声明一个表单字段用哪种编辑控件渲染。
type FieldType uint8

const (
	// FieldText 单行文本。
	FieldText FieldType = iota
	// FieldPassword 密码框（可显隐）。
	FieldPassword
	// FieldNumber 数值，用原生 NumberInput 步进。
	FieldNumber
	// FieldTextarea 多行文本。
	FieldTextarea
	// FieldCheckbox 单个勾选框。
	FieldCheckbox
	// FieldSelect 从 Options 里下拉选择（复用 ComboBox 单选）。
	FieldSelect
	// FieldMask 掩码输入（用 Mask）。
	FieldMask
)

// Field 描述一个表单字段。Name 是字段标识，须唯一。
// Validate 返回错误消息（空串表示通过），只在有值时由 checkField 调用；
// Required 由 FormState 内建处理，无需写进 Validate。
type Field struct {
	Name        string
	Type        FieldType
	Label       string
	Placeholder string
	Description string
	Required    bool
	Disabled    bool
	// Options 供 FieldSelect 使用。
	Options []ComboBoxOption
	// Mask 供 FieldMask 使用，如 "9999-99-99"。
	Mask string
	// Min/Max/Step 供 FieldNumber 使用。
	Min, Max, Step float64
	// Validate 是自定义校验，返回错误消息或空串。
	Validate func(value string) string
}

// FormState 是表单的纯逻辑模型：值、错误、触碰、提交防重。
// 不依赖 ui，可脱离渲染单测。零值不可用，请用 NewFormState 构造。
//
// 值/错误/触碰按字段顺序存在切片里（而非 map），因此 valuePtr 能给出
// 稳定且可寻址的指针，直接绑定给原生输入控件。
type FormState struct {
	fields     []Field
	index      map[string]int
	values     []string
	errs       []string
	touchedS   []bool
	submitting bool
}

// NewFormState 用给定字段构造表单状态，values 初始化为空串。
// 字段名重复时后者覆盖索引，但仍保留两个定义；调用方应保证唯一。
func NewFormState(fields ...Field) *FormState {
	f := &FormState{
		fields:   append([]Field(nil), fields...),
		index:    make(map[string]int, len(fields)),
		values:   make([]string, len(fields)),
		errs:     make([]string, len(fields)),
		touchedS: make([]bool, len(fields)),
	}
	for i, fl := range fields {
		f.index[fl.Name] = i
	}
	return f
}

// Fields 返回字段定义的只读副本，供视图遍历渲染。
func (f *FormState) Fields() []Field { return append([]Field(nil), f.fields...) }

// Field 按名取字段定义。
func (f *FormState) Field(name string) (Field, bool) {
	i, ok := f.index[name]
	if !ok {
		return Field{}, false
	}
	return f.fields[i], true
}

// valuePtr 返回字段值的可寻址、跨帧稳定的指针，供原生输入控件直接绑定；
// 未知字段返回指向临时变量的指针（不写回模型），避免 panic。
func (f *FormState) valuePtr(name string) *string {
	i, ok := f.index[name]
	if !ok {
		tmp := ""
		return &tmp
	}
	return &f.values[i]
}

// Value 返回字段当前值；未知字段返回空串。
func (f *FormState) Value(name string) string {
	if i, ok := f.index[name]; ok {
		return f.values[i]
	}
	return ""
}

// SetValue 写入字段值，不改 touched（供外部预填/回填）。
func (f *FormState) SetValue(name, v string) {
	if i, ok := f.index[name]; ok {
		f.values[i] = v
	}
}

// Bool 把字段值当作布尔解析（"true"/"1"/"on"/"yes" 视为真）。
func (f *FormState) Bool(name string) bool {
	switch strings.ToLower(f.Value(name)) {
	case "true", "1", "on", "yes":
		return true
	}
	return false
}

// SetBool 以 "true"/"false" 写入布尔字段值。
func (f *FormState) SetBool(name string, b bool) {
	if b {
		f.SetValue(name, "true")
	} else {
		f.SetValue(name, "false")
	}
}

// Touched 返回字段是否被用户编辑过（用于「只在触碰后报错」）。
func (f *FormState) Touched(name string) bool {
	if i, ok := f.index[name]; ok {
		return f.touchedS[i]
	}
	return false
}

// SetTouched 标记字段已触碰。
func (f *FormState) SetTouched(name string) {
	if i, ok := f.index[name]; ok {
		f.touchedS[i] = true
	}
}

// Error 返回字段当前错误消息（validate 后才有）；空串表示无错误。
func (f *FormState) Error(name string) string {
	if i, ok := f.index[name]; ok {
		return f.errs[i]
	}
	return ""
}

// Errors 返回所有非空错误的副本。
func (f *FormState) Errors() map[string]string {
	out := make(map[string]string)
	for i, fl := range f.fields {
		if f.errs[i] != "" {
			out[fl.Name] = f.errs[i]
		}
	}
	return out
}

// Values 返回所有字段值的副本。
func (f *FormState) Values() map[string]string {
	out := make(map[string]string, len(f.fields))
	for i, fl := range f.fields {
		out[fl.Name] = f.values[i]
	}
	return out
}

// checkField 是纯校验：先查必填，再跑自定义 Validate，返回错误消息或空串。
// 不依赖 FormState，供单测。非必填且空值时跳过 Validate，避免空值误报格式错误。
func checkField(fl Field, value string) string {
	v := strings.TrimSpace(value)
	if fl.Required && v == "" {
		return fl.Label + " is required"
	}
	if fl.Validate == nil || v == "" {
		return ""
	}
	return fl.Validate(value)
}

// validateField 计算并缓存单字段错误，返回该错误。
func (f *FormState) validateField(name string) string {
	i, ok := f.index[name]
	if !ok {
		return ""
	}
	msg := checkField(f.fields[i], f.values[i])
	f.errs[i] = msg
	return msg
}

// Validate 校验全部字段，写入 errors、标记全部 touched，返回是否整体通过。
func (f *FormState) Validate() bool {
	ok := true
	for i, fl := range f.fields {
		f.touchedS[i] = true
		if msg := checkField(fl, f.values[i]); msg != "" {
			f.errs[i] = msg
			ok = false
		} else {
			f.errs[i] = ""
		}
	}
	return ok
}

// IsValid 在不改动 touched 的前提下判断当前是否可提交。
func (f *FormState) IsValid() bool {
	for i, fl := range f.fields {
		if checkField(fl, f.values[i]) != "" {
			return false
		}
	}
	return true
}

// BeginSubmit 尝试进入提交态：已在提交中返回 false（防重复提交），
// 否则置 submitting 并返回 true。宿主在异步完成后调用 EndSubmit。
func (f *FormState) BeginSubmit() bool {
	if f.submitting {
		return false
	}
	f.submitting = true
	return true
}

// EndSubmit 退出提交态。
func (f *FormState) EndSubmit() { f.submitting = false }

// Submitting 报告当前是否处于提交中。
func (f *FormState) Submitting() bool { return f.submitting }

// Reset 清空值、错误、触碰与提交态，回到初始状态。
func (f *FormState) Reset() {
	for i := range f.values {
		f.values[i] = ""
		f.errs[i] = ""
		f.touchedS[i] = false
	}
	f.submitting = false
}
