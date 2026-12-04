package media

import (
	"errors"
	"net/http"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

// failTransport makes every request error out.
type failTransport struct{}

func (failTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("offline")
}

// A failed fetch keeps NetImage laid out, not panicking.
func TestNetImagePlaceholder(t *testing.T) {
	defer netimage.SetClient(http.DefaultClient)
	netimage.SetClient(&http.Client{Transport: failTransport{}})
	tt := ui.NewTester(func(c *ui.Context) {
		NetImage(c, "Remote", "https://example.test/a.png", NetImageOptions{Ratio: 16.0 / 9})
	}, 320, 200)
	tt.Frame()
	if r, ok := tt.Find("Remote"); !ok || r.W < 1 {
		t.Errorf("image box missing: %+v", r)
	}
	panics(t, "no url", func() {
		render(func(c *ui.Context) { NetImage(c, "x", "", NetImageOptions{}) })
	})
}
