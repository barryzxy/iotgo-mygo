package social

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func padded(view func()) func() {
	return func() { ui.Column().Style(s.Padding(10), s.Gap(8)).Children(func() { view() }) }
}

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(2 * time.Second)
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

// hush settles the picture and hands back its pixels, so a later host
// write can be compared against a frame that has come to rest.
func hush(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	settles(t, tt)
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(200 * time.Millisecond)
	if !bytes.Equal(a, tt.Image().Pix) {
		t.Fatal("picture still moving before the host write")
	}
	return a
}

// moved reports that a host write made outside the view reached the
// picture: a mirror that only runs one way leaves the frame as it was.
func moved(t *testing.T, tt *ui.Tester, a []byte) {
	t.Helper()
	settles(t, tt)
	if bytes.Equal(a, tt.Image().Pix) {
		t.Error("picture did not follow the host write")
	}
}

func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Warning {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

func testUser() User {
	return User{ID: "ana", Name: "Ana", Handle: "@ana", Bio: "Designer"}
}

func testPost() PostData {
	return PostData{ID: "p1", Text: "Shipping", Author: testUser(), Likes: 2, Comments: 1}
}
