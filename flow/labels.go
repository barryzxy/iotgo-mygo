package flow

// Labels 是屏幕为辅助技术读出的文案。库内无翻译器：应用随图一并提供。
//
// 仅收录屏幕自身拥有的措辞。节点标题、行与 tooltip 由作者撰写，
// 写入前已翻译，故不经由此结构。
type Labels struct {
	// Off、Running、Warning、Alarm、Fault 命名 tag 所报设备状态；
	// NoData 表示没有任何应答。
	Off     string
	Running string
	Warning string
	Alarm   string
	Fault   string
	NoData  string
	Forced  string
	Masked  string
	ZoomIn  string
	ZoomOut string
	Fit     string
	Undo    string
	Redo    string
	// Minimap 是画布旁浮动的总览，按所绘内容命名而非按钮名。
	Minimap string
}

// DefaultLabels 是应用留空字段时屏幕回退的英文措辞。
func DefaultLabels() Labels {
	return Labels{
		Off: "Off", Running: "Running", Warning: "Warning",
		Alarm: "Alarm", Fault: "Fault", NoData: "No data",
		Forced: "Forced", Masked: "Masked",
		ZoomIn: "Zoom in", ZoomOut: "Zoom out", Fit: "Fit",
		Undo: "Undo", Redo: "Redo", Minimap: "Overview",
	}
}

// withDefaults 填补应用未提供的措辞，调用方可只翻译部分字段。
func withDefaults(l Labels) Labels {
	d := DefaultLabels()
	if l.Off == "" {
		l.Off = d.Off
	}
	if l.Running == "" {
		l.Running = d.Running
	}
	if l.Warning == "" {
		l.Warning = d.Warning
	}
	if l.Alarm == "" {
		l.Alarm = d.Alarm
	}
	if l.Fault == "" {
		l.Fault = d.Fault
	}
	if l.NoData == "" {
		l.NoData = d.NoData
	}
	if l.Forced == "" {
		l.Forced = d.Forced
	}
	if l.Masked == "" {
		l.Masked = d.Masked
	}
	if l.ZoomIn == "" {
		l.ZoomIn = d.ZoomIn
	}
	if l.ZoomOut == "" {
		l.ZoomOut = d.ZoomOut
	}
	if l.Fit == "" {
		l.Fit = d.Fit
	}
	if l.Undo == "" {
		l.Undo = d.Undo
	}
	if l.Redo == "" {
		l.Redo = d.Redo
	}
	if l.Minimap == "" {
		l.Minimap = d.Minimap
	}
	return l
}
