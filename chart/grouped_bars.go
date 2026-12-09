package chart

import "github.com/egoist/mygo/ui"

// GroupedBarsOptions 用于配置 GroupedBars。
type GroupedBarsOptions = LineOptions

// GroupedBars 每个标签并排摆放各系列的柱。
func GroupedBars(label string, labels []string, series []Series, at *int, o GroupedBarsOptions) ui.Element {
	return grouped("GroupedBars", label, labels, series, at, o)
}
