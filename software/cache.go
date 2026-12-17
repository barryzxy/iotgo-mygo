package software

// cache.go is the shelf's memory between runs: the answer the release service gave
// last time, written into a folder the host owns, so a window opens onto a shelf
// instead of onto a wait.
//
// Two rules decide what goes into the file.
//
// Only what the page can show without promising anything: the application list and
// the release stream, which the service answers to anybody. Never a ticket - a
// guarded package's address is bought with a session and expires in minutes, so
// keeping one would turn the operator's press into the failure rather than the
// shelf's own read into a retry.
//
// And only what the whole page can stand behind. The window opens narrowed to the
// platform it runs on, so the file carries that platform and is only taken back as the
// stream under it: a cached answer read for one filter and shown under another is a
// shorter shelf than one line in the file can explain. An application filter is still
// never remembered, since the filtered reads are one application's few pages, which is
// the part of the wait nobody complains about.
//
// Every failure here is silent and answers with nothing. A file that cannot be read,
// was written by another service, or came out of a truncated run is no answer at all:
// the shelf then behaves exactly as it did before it had a memory - it asks, and it
// waits. A cache that could make the page show less than nothing would cost more than
// the seconds it saves.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// cacheFile names the one file the shelf keeps inside the host's cache folder. The
// name is the library's rather than the host's so six desktops reading one release
// service write one shape of file instead of six.
const cacheFile = "shelf-cache.json"

// cacheReleases bounds what is written back. The stream is read a hundred at a time
// up to a thousand, and a release carries its notes - so the whole of it is megabytes
// of prose rewritten on every open, for a column a person reads down once. Past the
// bound the file says so with the same flag the page uses, rather than letting the
// first few hundred cards pass for the shelf.
const cacheReleases = 300

// shelfCache is the file: one platform's stream, along with the application list that
// the same read brought back with it.
type shelfCache struct {
	// Service is the origin the answer came from. The shelf is opened against
	// whatever the host's update address says today, and an operator who points it
	// at another server must not be shown the previous one's software.
	Service string `json:"service"`

	// Target is the platform the stream was read for, empty for the whole shelf. Since
	// the window opens narrowed to this machine, a file that did not say whose releases
	// it holds would answer for another system and be shown as this one's. A file
	// written before the field existed reads as the whole shelf, which is what it is.
	Target string `json:"target,omitempty"`

	// ReadAt is when the service answered, not when the file was written: a copy
	// moved between machines still says how old the shelf standing on it is.
	ReadAt time.Time `json:"readAt"`

	Apps      []App     `json:"apps,omitempty"`
	SiteTotal int64     `json:"siteTotal"`
	Releases  []Release `json:"releases"`
	Total     int64     `json:"total"`

	// Partial says the stream was cut at cacheReleases rather than read to its end,
	// which is the difference between a short list and a short list that knows it.
	Partial bool `json:"partial,omitempty"`
}

// cachePath is where the file goes, or "" when the host gave no folder to keep one in.
// An empty answer from the closure is the same thing: a host whose data directory has
// not settled yet is better off with no memory than with a file beside the executable.
func (sw *Shelf) cachePath() string {
	if sw.o.CacheDir == nil {
		return ""
	}
	dir := sw.o.CacheDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, cacheFile)
}

// recall reads the file the first time it is wanted and keeps the answer for the rest
// of this window's life. It runs on the read's own goroutine: the file is a few
// hundred kilobytes, and a frame that froze while they were parsed would trade one
// wait for a worse one. Only one read is ever in flight - Reload returns while
// loading - so the field holding it has a single writer.
func (sw *Shelf) recall() *shelfCache {
	if sw.cached != nil {
		return sw.cached
	}
	path := sw.cachePath()
	if path == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		// No file is the normal first run, so it is not worth a line in the log;
		// anything else the read refused is.
		if !os.IsNotExist(err) {
			sw.logf("software shelf: reading the cached shelf: %v", err)
		}
		return nil
	}
	var c shelfCache
	if err := json.Unmarshal(raw, &c); err != nil {
		sw.logf("software shelf: the cached shelf is unreadable: %v", err)
		return nil
	}
	if c.Service != sw.o.Service {
		sw.logf("software shelf: the cached shelf came from %q, not from the service in use", c.Service)
		return nil
	}
	if len(c.Releases) == 0 && len(c.Apps) == 0 {
		return nil
	}
	sw.cached = &c
	return sw.cached
}

// restore puts the remembered shelf on the page before the service is heard from. It
// only ever fills what is missing: a shelf already carrying an answer is showing
// something fresher than the file, and a page narrowed to an application was never
// answered by it.
func (sw *Shelf) restore(appCode, target string, withApps bool) {
	c := sw.recall()
	if c == nil || appCode != "" {
		return
	}
	// A remembered stream says which shelf it holds. Read for one platform, it answers
	// that platform and no other. Read for the whole shelf, it answers any single platform
	// by keeping the cards that stand under it - arithmetic rather than a new promise, and
	// honest only while the file is the whole shelf rather than its first cacheReleases,
	// since a cut one cannot say how many a platform has when it cannot say how many there
	// are. The application list says nothing about a platform, so the left column comes
	// from the file whichever filter the window opened under.
	list, exact, total, partial := c.Releases, c.Target == target, c.Total, c.Partial
	if !exact {
		switch {
		case c.Target != "" || c.Partial:
			list = nil
		default:
			list = onTarget(c.Releases, target)
			total, partial = int64(len(list)), false
		}
	}
	stream := len(list) > 0 && len(sw.releases) == 0
	apps := withApps && len(c.Apps) > 0 && len(sw.apps) == 0
	if !stream && !apps {
		return
	}
	sw.set(func() {
		if apps {
			sw.apps, sw.siteTotal = c.Apps, c.SiteTotal
		}
		if stream {
			sw.releases, sw.total, sw.partial = list, total, partial
			sw.readAt = c.ReadAt
		}
	})
}

// onTarget is one platform's share of a stream that holds several, which is what the
// shelf's filter would have asked the service for.
func onTarget(list []Release, target string) []Release {
	out := make([]Release, 0, len(list))
	for _, rel := range list {
		if rel.Target == target {
			out = append(out, rel)
		}
	}
	return out
}

// remember writes what a clean read landed, under the platform that read ran on, and is
// not called for one that failed or stopped short: the file should keep the last whole
// answer rather than be overwritten by the outage that followed it. It runs on the read's
// goroutine, so the write never holds up the frame.
func (sw *Shelf) remember(at time.Time, target string, apps []App, site int64, all []Release, total int64) {
	path := sw.cachePath()
	if path == "" {
		return
	}
	// An answer with nothing in it is not remembered. A service having a bad day and a
	// service with nothing published look the same from here, and the difference between
	// them is only visible in what the next open finds - so the file keeps what it knew
	// until a read comes back with something to say.
	if len(apps) == 0 && len(all) == 0 {
		return
	}
	c := shelfCache{
		Service:   sw.o.Service,
		Target:    target,
		ReadAt:    at,
		Apps:      apps,
		SiteTotal: site,
		Releases:  all,
		Total:     total,
	}
	if len(all) > cacheReleases {
		c.Releases, c.Partial = all[:cacheReleases], true
	}
	raw, err := json.Marshal(c)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o755)
	}
	if err == nil {
		// Written under a temporary name and renamed onto the file: a run killed
		// halfway through the write leaves the previous shelf whole, which is the
		// difference between the next open showing what was there yesterday and
		// showing nothing because of a truncated read.
		tmp := path + ".tmp"
		if err = os.WriteFile(tmp, raw, 0o644); err == nil {
			err = os.Rename(tmp, path)
		} else {
			_ = os.Remove(tmp)
		}
	}
	if err != nil {
		sw.logf("software shelf: keeping the shelf for next time: %v", err)
		return
	}
	sw.cached = &c
}

// stamp says when the shelf on screen was read, in as many characters as it needs: a
// minute ago and last month are not the same sentence to a person deciding whether to
// trust what they are about to install. Within the day it is a time, after it a date -
// both in the shape the rest of the page already prints dates in.
func stamp(now, at time.Time) string {
	if at.IsZero() {
		return ""
	}
	if at.Year() == now.Year() && at.YearDay() == now.YearDay() {
		return at.Format("15:04")
	}
	return at.Format("2006-01-02")
}
