package button

import (
	"math"
	"testing"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestDownloadButton(t *testing.T) {
	progress := ui.NewSignal(0.0)
	clicks := 0
	tt := uitest.Open(t, func() {
		kit.Click(DownloadButton("Download", progress), sound.Tap, func() {
			clicks++
		})
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Download"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 || !appended(before, sound.Tap) {
		t.Errorf("idle click: clicks=%d, cues=%v", clicks, sound.Recent())
	}
	progress.Set(0.5)
	tt.Frame()
	settles(t, tt, "Download progress")
	progress.Set(1)
	tt.Frame()
	settles(t, tt, "Download done")
	if !appended(before, sound.Success) {
		t.Error("completion did not play Success")
	}
	panics(t, "Download progress", func() {
		ui.Render(func() { DownloadButton("Download", math.NaN()) }, 10, 10, 1)
	})
	quiet(t, tt)
}

func TestUploadButton(t *testing.T) {
	path := ""
	progress := ui.NewSignal(0.0)
	tt := uitest.Open(t, func() { UploadButton("Upload", &path, progress) }, 300, 200)
	before := baseline()
	progress.Set(1)
	tt.Frame()
	settles(t, tt, "Upload done")
	if !appended(before, sound.Success) {
		t.Error("completion did not play Success")
	}
	panics(t, "Upload path", func() { ui.Render(func() { UploadButton("Upload", nil, 0) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestSubmitButton(t *testing.T) {
	state := ui.NewSignal(int(SubmitIdle))
	tt := uitest.Open(t, func() {
		SubmitButton("Submit", func() SubmitState { return SubmitState(state.Get()) })
	}, 300, 200)
	before := baseline()
	state.Set(int(SubmitSuccess))
	tt.Frame()
	settles(t, tt, "Submit success")
	state.Set(int(SubmitError))
	tt.Frame()
	settles(t, tt, "Submit error")
	if !appended(before, sound.Success, sound.Error) {
		t.Errorf("cues %v", sound.Recent())
	}
	state.Set(int(SubmitLoading))
	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("loading spinner did not start")
	}
	if err := tt.Click("Submit"); err != nil {
		t.Fatal(err)
	}
	panics(t, "Submit state", func() {
		ui.Render(func() {
			bad := ui.NewSignal(SubmitState(9))
			SubmitButton("Submit", func() SubmitState { return SubmitState(bad.Get()) })
		}, 10, 10, 1)
	})
	quiet(t, tt)
}
