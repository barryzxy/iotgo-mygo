package geo

import (
	"errors"
	"net/http"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

// dead fails every tile fetch, like an offline run.
type dead struct{}

func (dead) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("offline")
}

// A live tile map keeps its pins when tiles fail.
func TestTileMapPins(t *testing.T) {
	defer netimage.SetClient(http.DefaultClient)
	netimage.SetClient(&http.Client{Transport: dead{}})
	view := ui.NewSignal(View{Center: studio, Zoom: 12})
	tt := ui.NewTester(padded(func() {
		TileMap(view, []MapPin{{Name: "Studio", At: studio}}, TileMapOptions{Width: 320, Height: 200})
	}), 400, 320)
	tt.Frame()
	if _, ok := tt.Find("Studio"); !ok {
		t.Errorf("pin missing from %q", tt.Texts())
	}
	panics(t, "zoom", func() {
		TileMap(ui.NewSignal(View{Center: studio, Zoom: 12}), nil, TileMapOptions{Zoom: 40})
	})
}
