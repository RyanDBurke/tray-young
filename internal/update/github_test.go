package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// testClient returns a client that talks to a server on this PC instead of GitHub.
func testClient(t *testing.T, answer http.HandlerFunc) *client {
	t.Helper()
	srv := httptest.NewServer(answer)
	t.Cleanup(srv.Close)
	c := newClient()
	c.url, c.downloads = srv.URL+"/latest", srv.URL+"/download/"
	return c
}

func sample(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestParse(t *testing.T) {
	const x64 = "85c7bff7102c222bcbe73ae499229d7b1efcc9a55eb82e39d7ea4271a82fdcde"
	real := string(sample(t))
	for name, want := range map[string]struct {
		size int
		sum  string
	}{
		"tray-young-x64.zip":   {3392657, x64},
		"tray-young-arm64.zip": {3047364, "3e5f51af5eab69539c7d14085fd0922ea1ce7435ae7b88b8bbd8658177adbc2c"},
	} {
		r, err := parse([]byte(real), name, downloadsURL)
		if err != nil || r.Version != "0.1.0" || r.size != want.size || fmt.Sprintf("%x", r.sha256) != want.sum || r.url != downloadsURL+"v0.1.0/"+name {
			t.Errorf("%s: got %+v, %v", name, r, err)
		}
	}

	for _, tt := range []struct{ name, old, new string }{
		{"not JSON", real, "<html>"},
		{"nothing in it", real, "{}"},
		{"a prerelease", `"prerelease": false`, `"prerelease": true`},
		{"a draft", `"draft": false`, `"draft": true`},
		{"a prerelease's tag", `"tag_name": "v0.1.0"`, `"tag_name": "v0.1.0-rc.1"`},
		{"an odd tag", `"tag_name": "v0.1.0"`, `"tag_name": "nightly"`},
		{"no zip for this processor", `"name": "tray-young-x64.zip"`, `"name": "tray-young.zip"`},
		{"no checksum", `"sha256:` + x64 + `"`, `null`},
		{"another kind of checksum", `sha256:` + x64, `md5:` + x64},
		{"half a checksum", x64, x64[:32]},
		{"a checksum that isn't hex", x64, "z" + x64[1:]},
		{"no size", `"size": 3392657`, `"size": 0`},
		{"too big", `"size": 3392657`, `"size": 999999999`},
		{"on another site", downloadsURL + "v0.1.0/tray-young-x64.zip", "https://example.com/tray-young-x64.zip"},
		{"in another repo", downloadsURL + "v0.1.0/tray-young-x64.zip", "https://github.com/someone/else/releases/download/v0.1.0/tray-young-x64.zip"},
	} {
		changed := strings.Replace(real, tt.old, tt.new, 1)
		if changed == real {
			t.Fatalf("%s: the sample doesn't have %s", tt.name, tt.old)
		}
		if r, err := parse([]byte(changed), "tray-young-x64.zip", downloadsURL); err == nil {
			t.Errorf("%s: no error, and got %+v", tt.name, r)
		}
	}
}

// Every processor the app is built for has a download.
func TestZips(t *testing.T) {
	if zips[runtime.GOARCH] == "" || len(zips) != 2 {
		t.Errorf("the downloads are %v, on %s", zips, runtime.GOARCH)
	}
}

func TestLatest(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.String() != "/latest" {
			t.Errorf("got %s %s", r.Method, r.URL)
		}
		for name, value := range r.Header {
			if name != "User-Agent" && name != "Accept-Encoding" && name != "Connection" {
				t.Errorf("sent an unexpected header, %s", name)
			}
			if name == "User-Agent" && !strings.HasPrefix(value[0], "Go-http-client/") {
				t.Errorf("the user agent is %q", value)
			}
		}
		w.Write(sample(t))
	})
	c.downloads = downloadsURL
	if r, err := c.latest(context.Background()); err != nil || r.Version != "0.1.0" {
		t.Errorf("got %+v, %v", r, err)
	}

	for name, answer := range map[string]http.HandlerFunc{
		"over the limit":  func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "{}", http.StatusForbidden) },
		"a server error":  func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
		"a redirect":      func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/latest", http.StatusFound) },
		"far too much":    func(w http.ResponseWriter, _ *http.Request) { w.Write(make([]byte, maxResponse+1)) },
		"no release ever": func(w http.ResponseWriter, _ *http.Request) { http.NotFound(w, nil) },
	} {
		if r, err := testClient(t, answer).latest(context.Background()); err == nil {
			t.Errorf("%s: no error, and got %+v", name, r)
		}
	}
	if c := newClient(); c.check.Timeout != checkTimeout || c.transfer.Timeout != downloadTimeout {
		t.Errorf("the timeouts are %v and %v", c.check.Timeout, c.transfer.Timeout)
	}
}

// useTemp gives the test a temp folder of its own.
func useTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMP", dir)
	t.Setenv("TEMP", dir)
	return dir
}

func makeZip(t *testing.T, files ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, name := range files {
		f, err := w.Create(name)
		if err == nil {
			_, err = f.Write([]byte("contents of " + name))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestDownload(t *testing.T) {
	good := makeZip(t, exeName, "LICENSE.txt", "OFL.txt")
	changed := bytes.Clone(good)
	changed[len(changed)/2] ^= 1
	send := func(data []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.Write(data) }
	}
	for _, tt := range []struct {
		name     string
		expected []byte // what the size and the checksum are for
		answer   http.HandlerFunc
		ok       bool
	}{
		{"a good one", good, send(good), true},
		{"it's changed", good, send(changed), false},
		{"it's cut short", good, send(good[:len(good)-1]), false},
		{"there's more", good, send(append(bytes.Clone(good), 0)), false},
		{"the connection is lost", good, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", fmt.Sprint(len(good)))
			w.Write(good[:len(good)/2])
		}, false},
		{"not a zip", []byte("hello"), send([]byte("hello")), false},
		{"no exe", makeZip(t, "LICENSE.txt"), send(makeZip(t, "LICENSE.txt")), false},
		{"an exe somewhere else", makeZip(t, "../"+exeName, "x/"+exeName), send(makeZip(t, "../"+exeName, "x/"+exeName)), false},
		{"an error", good, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			w.Write(good)
		}, false},
		{"it's sent to another site", good, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/elsewhere" {
				t.Error("it went there")
			}
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
		}, false},
	} {
		temp := useTemp(t)
		c := testClient(t, tt.answer)
		exe, err := c.download(context.Background(), Release{url: c.downloads, size: len(tt.expected), sha256: sha256.Sum256(tt.expected)})
		if tt.ok {
			data, readErr := os.ReadFile(exe)
			if err != nil || readErr != nil || string(data) != "contents of "+exeName || filepath.Base(exe) != exeName || filepath.Dir(filepath.Dir(exe)) != temp {
				t.Errorf("%s: got %q in %s, %v, %v", tt.name, data, exe, err, readErr)
			}
			continue
		}
		if err == nil || exe != "" {
			t.Errorf("%s: no error, and got %s", tt.name, exe)
		}
		if left, _ := os.ReadDir(temp); len(left) > 0 {
			t.Errorf("%s: it left %v", tt.name, left)
		}
	}
}

func TestDownloadStops(t *testing.T) {
	useTemp(t)
	stop := make(chan struct{})
	c := testClient(t, func(http.ResponseWriter, *http.Request) { <-stop })
	defer close(stop) // before the server closes, which waits for it
	c.transfer.Timeout = 50 * time.Millisecond
	if _, err := c.download(context.Background(), Release{url: c.downloads, size: 1}); err == nil {
		t.Error("no error after the timeout")
	}
}

func TestMayDownloadFrom(t *testing.T) {
	for address, want := range map[string]bool{
		"https://release-assets.githubusercontent.com/github-production-release-asset/1?sp=r": true,
		"https://objects.githubusercontent.com/x":                                             true,
		"http://release-assets.githubusercontent.com/x":                                       false,
		"https://githubusercontent.com.example.com/x":                                         false,
		"https://evilgithubusercontent.com/x":                                                 false,
		"https://example.com/.githubusercontent.com":                                          false,
	} {
		u, err := url.Parse(address)
		if err != nil {
			t.Fatal(err)
		}
		if got := mayDownloadFrom(u); got != want {
			t.Errorf("%s: got %v", address, got)
		}
	}
}
