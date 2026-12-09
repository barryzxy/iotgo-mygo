package data

import (
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CSVPreviewOptions 用于配置 CSVPreview。
type CSVPreviewOptions struct {
	// Header 命名表头开关；Column 接收列号。
	Header, Column, Empty string
	// Height 限制行区高度；零则全部展开。
	Height float32
}

// CSVPreview 表格化 CSV；开关定表头。text 归宿主，变更时再读；
// 1.0 若把 text 当值传入会一直显示首段。
func CSVPreview(label string, text *string, header *bool, o CSVPreviewOptions) ui.Element {
	c := ui.Current()
	if label == "" || text == nil || header == nil {
		panic("data: CSVPreview needs a label and a header switch")
	}
	def(&o.Header, "First row is a header")
	def(&o.Column, "Column %d")
	def(&o.Empty, "No rows")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup).Label(label)
	// 绘制时 heads/body 读开关与 text；首行定列或变正文、
	// 或 text 变时重建表。
	heads, bodySig := host(header), host(text)
	type preview struct {
		text  string
		named bool
	}
	return root.Children(func() {
		choice.Switch(o.Header, header).OnChange(func() {
			kit.Log("CSVPreview", "header", "on", *header)
		})
		ui.DynamicOn(func() preview { return preview{bodySig.Get(), heads.Get()} }, func(p preview) {
			recs, err := csv.NewReader(strings.NewReader(p.text)).ReadAll()
			kit.Log("CSVPreview", "parsed", "rows", len(recs), "failed", err != nil)
			if err != nil {
				ui.Text(err.Error()).Style(s.TextColor(s.Palette.Danger))
				return
			}
			if len(recs) == 0 {
				kit.Muted(o.Empty)
				return
			}
			var cols []Column
			for i, name := range recs[0] {
				if !p.named || name == "" {
					name = fmt.Sprintf(o.Column, i+1)
				}
				cols = append(cols, Column{Title: name})
			}
			rows := recs
			if p.named {
				rows = recs[1:]
			}
			table := frame(label).Style(kit.Enter)
			table.Children(func() {
				head(table, "CSVPreview", cols, nil, nil, nil)
				bodyRows(table, len(rows), o.Height, rows, cols)
			})
		})
	})
}

// bodyRows 排布预览行：表体单元格来自解析记录。
func bodyRows(table ui.Element, n int, h float32, rows [][]string, cols []Column) {
	body(table, n, h, picks{}, func(i int) {
		line(hovered(nil), cols, nil, func(col int) { ui.Text(rows[i][col]).Style(s.SingleLine(true)) })
	})
}
