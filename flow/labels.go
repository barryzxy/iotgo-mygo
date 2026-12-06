package flow

// Labels are the words a screen reads out for assistive technology. The
// library keeps no translator: the app hands these over with the diagram.
//
// Only the words the screen itself owns are here. A node's title, its rows
// and its tooltip come from the screen's author and are translated before
// they are written down, so they never pass this way.
type Labels struct {
	// Off, Running, Warning, Alarm and Fault name what a tag says a part
	// of the plant is doing; NoData is the state nothing answered for.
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
	// Minimap is the overview floated beside the canvas, named for what it
	// pictures rather than for a button.
	Minimap string
}

// DefaultLabels are the English words a screen falls back on when the app
// hands over a field it left empty.
func DefaultLabels() Labels {
	return Labels{
		Off: "Off", Running: "Running", Warning: "Warning",
		Alarm: "Alarm", Fault: "Fault", NoData: "No data",
		Forced: "Forced", Masked: "Masked",
		ZoomIn: "Zoom in", ZoomOut: "Zoom out", Fit: "Fit",
		Undo: "Undo", Redo: "Redo", Minimap: "Overview",
	}
}

// withDefaults fills the words the app left out, so a caller may hand over
// only the ones it translates and keep the rest.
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
