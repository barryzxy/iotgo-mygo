package software

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// fetchHTTP pulls a package. It sets no timeout of its own: a setup program is
// tens of megabytes, and a client that bounds the whole transfer stops the ones
// on a slow line rather than the ones that have stalled.
var fetchHTTP = &http.Client{}

// fetchChunk is how much comes down before the shelf is told about it. Counting
// every read would wake the window thousands of times a second for nothing; the
// progress line only needs to move often enough to be seen moving, and a few
// hundred kilobytes is both.
const fetchChunk = 256 << 10

// Fetch writes the file at rawURL to dst, saying how far it has got. The whole
// file is written before anything is said about success: an installer that is
// three quarters there is not an installer, and a partially written file left
// behind as though it were complete is how a person comes to run a broken one,
// so a failure removes what was being written.
func Fetch(rawURL, dst string, onProgress func(done, total int64)) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	// A package is fetched over http(s) and nothing else. The address comes from
	// the release service rather than from a person, but it is read off the
	// network all the same, and a scheme that opens a local file is not
	// something a download button should ever be able to ask for.
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%s is not a downloadable address", rawURL)
	}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := fetchHTTP.Do(req)
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		reason, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return fmt.Errorf("%s from %s: %s", resp.Status, rawURL, strings.TrimSpace(string(reason)))
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	kept := false
	defer func() {
		if !kept {
			f.Close()
			_ = os.Remove(dst)
		}
	}()

	total := resp.ContentLength
	var done, told int64
	buf := make([]byte, 64<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			done += int64(n)
			// Measured by what has moved since the last word rather than by the
			// size of one read: the body arrives in the buffer's sixty-four
			// kilobytes, so a threshold compared against a single read would
			// silence the line for the whole of the download.
			if onProgress != nil && done-told >= fetchChunk {
				told = done
				onProgress(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	kept = true
	// The last word on progress is the size that actually landed: a transfer
	// the server cut short returns an error above and never reaches here, so
	// what this says is that the bar should read full rather than stop where the
	// last reported chunk happened to fall.
	if onProgress != nil {
		onProgress(done, maxInt64(done, total))
	}
	return nil
}

// VerifySHA256 checks a downloaded file against the digest the service
// published with it. An empty want is "the service said nothing", which is not a
// failure: there are releases published without a checksum, and a shelf that
// refused them would be holding a person to a promise the platform never made.
func VerifySHA256(path, want string) error {
	want = strings.ToLower(strings.TrimSpace(want))
	if want == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("the file's checksum is %s, not the %s the release promised", got, want)
	}
	return nil
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
