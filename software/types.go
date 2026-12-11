// Package software is the release service's front page: what the platform
// ships, and the two presses that take a package off it — Download, which
// lands the file in this run's package folder, and Install, which lands it and
// hands it to the operating system.
//
// 分层上属领域件（tier 5）：它把数据、取包与一屏页面收在一起，公开面既有
// ParseApps 这样的纯函数，也有 Shelf 这样带状态的窗口正文，不是一文件一组件
// 的 ui.Element 门面，故与 flow、packager 同例挂进 ours——注释与文件组织沿用
// 本仓习惯，分层与文件长度照样守。
//
// 这个包不开窗口、不持有会话：窗口的标题、尺寸、主题与 toast 归宿主
// （shell.WindowOptions.Content 传 Shelf.Page），发布服务的读写归宿主实现
// Cloud 接口注入，落包目录与「只从发布服务取字节」的基准地址走 Options 传进来。
// 页面上每个数字都是服务自己报的：下载数、大小、摘要、构建日期、当前版本，
// 这里不自己相加、四舍五入或比较，因为一个会造数字的货架必须被人相信。
package software

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// The artifact kinds the release service names. They are the service's words,
// copied rather than invented: a kind spelled differently is a kind the shelf
// falls back to treating as an ordinary file, which is the quiet way a button
// goes missing.
const (
	KindArchive   = "archive"
	KindDelta     = "delta"
	KindInstaller = "installer"
	KindSums      = "sums"
	KindScript    = "script"
	KindManifest  = "manifest"
)

// App is one application the service hosts, with the platforms it ships for
// and the download counts the front page reads.
type App struct {
	Name      string
	IsDefault bool
	// Gated is the service's own say-so about whether its packages need a
	// session: false means anyone can take one, and the shelf can then promise
	// a download to somebody who has not signed in.
	Gated   bool
	Targets []string
	// DownloadTotal spans every version and platform of this application, so
	// it does not change as the page is turned.
	DownloadTotal int64
	TargetTotals  map[string]int64
}

// Artifact is one file inside a release.
type Artifact struct {
	ID          uint
	Kind        string
	Name        string
	Size        int64
	SHA256      string
	FromVersion string
	// URL is empty for an artifact the service guards, which is how the shelf
	// knows to ask for a ticket instead of fetching the address it was given.
	URL   string
	Gated bool
}

// Release is one published version of one application for one platform.
type Release struct {
	ID            uint
	App           string
	Target        string
	Version       string
	Notes         string
	Channel       string
	BuiltAt       string
	IsCurrent     bool
	DownloadCount int64
	Artifacts     []Artifact
}

// Catalog is a page of releases plus the paging the service actually answered
// with: it rounds an out-of-range page and size, and a shelf that kept its own
// numbers would turn to a page that is not there.
type Catalog struct {
	Releases []Release
	Total    int64
	Page     int
	PageSize int
}

// The service's own JSON shapes. They are kept apart from the types above
// because the field names are the service's business, while what the shelf
// carries is this app's: an unmarshal error is reported once, in one place.
type (
	appsWire struct {
		Apps []struct {
			App           string   `json:"app"`
			IsDefault     bool     `json:"isDefault"`
			Gated         bool     `json:"gated"`
			Targets       []string `json:"targets"`
			DownloadTotal int64    `json:"downloadTotal"`
			TargetTotals  []struct {
				Target        string `json:"target"`
				DownloadTotal int64  `json:"downloadTotal"`
			} `json:"targetTotals"`
		} `json:"apps"`
		DownloadTotal int64 `json:"downloadTotal"`
	}

	catalogWire struct {
		Items []struct {
			ID            uint   `json:"id"`
			App           string `json:"app"`
			Target        string `json:"target"`
			Version       string `json:"version"`
			Notes         string `json:"notes"`
			Channel       string `json:"channel"`
			BuiltAt       string `json:"builtAt"`
			IsCurrent     bool   `json:"isCurrent"`
			DownloadCount int64  `json:"downloadCount"`
			Files         []struct {
				ID          uint   `json:"id"`
				Kind        string `json:"kind"`
				Name        string `json:"name"`
				Size        int64  `json:"size"`
				SHA256      string `json:"sha256"`
				FromVersion string `json:"fromVersion"`
				URL         string `json:"url"`
				Gated       bool   `json:"gated"`
			} `json:"files"`
		} `json:"items"`
		Total    int64 `json:"total"`
		Page     int   `json:"page"`
		PageSize int   `json:"pageSize"`
	}
)

// ParseApps reads the service's answer about which applications it hosts, and
// the site-wide download count kept beside them. A body the shelf cannot read
// is said in words a person can act on — the service answers with its envelope
// even when it fails, so an unparseable body is a proxy or a version mismatch
// rather than an empty shelf.
func ParseApps(raw json.RawMessage) (apps []App, siteTotal int64, err error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, 0, nil
	}
	var wire appsWire
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, 0, fmt.Errorf("the release service answered with something unreadable: %w", err)
	}
	for _, a := range wire.Apps {
		name := strings.TrimSpace(a.App)
		if name == "" {
			continue
		}
		totals := make(map[string]int64, len(a.TargetTotals))
		for _, t := range a.TargetTotals {
			totals[strings.TrimSpace(t.Target)] = t.DownloadTotal
		}
		apps = append(apps, App{
			Name:          name,
			IsDefault:     a.IsDefault,
			Gated:         a.Gated,
			Targets:       a.Targets,
			DownloadTotal: a.DownloadTotal,
			TargetTotals:  totals,
		})
	}
	return apps, wire.DownloadTotal, nil
}

// ParseCatalog reads one page of releases.
func ParseCatalog(raw json.RawMessage) (Catalog, error) {
	var out Catalog
	if len(raw) == 0 || string(raw) == "null" {
		return out, nil
	}
	var wire catalogWire
	if err := json.Unmarshal(raw, &wire); err != nil {
		return out, fmt.Errorf("the release service answered with something unreadable: %w", err)
	}
	for _, r := range wire.Items {
		rel := Release{
			ID:            r.ID,
			App:           strings.TrimSpace(r.App),
			Target:        strings.TrimSpace(r.Target),
			Version:       strings.TrimSpace(r.Version),
			Notes:         r.Notes,
			Channel:       r.Channel,
			BuiltAt:       r.BuiltAt,
			IsCurrent:     r.IsCurrent,
			DownloadCount: r.DownloadCount,
		}
		for _, f := range r.Files {
			rel.Artifacts = append(rel.Artifacts, Artifact{
				ID:          f.ID,
				Kind:        strings.TrimSpace(f.Kind),
				Name:        strings.TrimSpace(f.Name),
				Size:        f.Size,
				SHA256:      strings.ToLower(strings.TrimSpace(f.SHA256)),
				FromVersion: strings.TrimSpace(f.FromVersion),
				URL:         strings.TrimSpace(f.URL),
				Gated:       f.Gated,
			})
		}
		out.Releases = append(out.Releases, rel)
	}
	out.Total = wire.Total
	// A page the service did not name is a page this app has no way to ask for
	// again, so the numbers it echoes back win over the ones sent.
	out.Page, out.PageSize = wire.Page, wire.PageSize
	return out, nil
}

// BuiltTime is when the release says it was built. The service writes RFC 3339
// in UTC; a release that names no readable time is undated rather than from
// the epoch, which is what lets the shelf leave the words out instead of
// claiming something was built fifty years ago.
func (r Release) BuiltTime() (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(r.BuiltAt))
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}
