package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"
)

const (
	// latestURL never gives a prerelease or a draft.
	latestURL = "https://api.github.com/repos/RyanDBurke/tray-young/releases/latest"

	// downloadsURL is how the address of every download starts.
	downloadsURL = "https://github.com/RyanDBurke/tray-young/releases/download/"

	// downloadsHost ends the names of the servers that GitHub sends downloads to.
	downloadsHost = ".githubusercontent.com"

	// These cover a whole request, including reading the response.
	checkTimeout    = 15 * time.Second
	downloadTimeout = 2 * time.Minute

	// All far above the usual 8 KB, 3 MB and 8 MB.
	maxResponse = 1 << 20
	maxZip      = 50 << 20
	maxExe      = 100 << 20
)

// zips are the names of the downloads, by what Go calls the processor.
var zips = map[string]string{"amd64": "tray-young-x64.zip", "arm64": "tray-young-arm64.zip"}

// Release is a release of the app, and its download for this PC's processor.
type Release struct {
	Version string // such as "0.2.0"

	url    string
	size   int
	sha256 [sha256.Size]byte
}

// client gets releases from GitHub.
type client struct {
	url, downloads  string
	check, transfer *http.Client
}

func newClient() *client {
	// Connect again for each request; see espn.NewClient.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	return &client{
		url:       latestURL,
		downloads: downloadsURL,
		check: &http.Client{Timeout: checkTimeout, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse // it then fails like any other bad status
		}},
		transfer: &http.Client{Timeout: downloadTimeout, Transport: transport, CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) > 3 || !mayDownloadFrom(r.URL) {
				return errors.New("update: the download was sent somewhere else")
			}
			return nil
		}},
	}
}

// mayDownloadFrom reports whether GitHub may send a download to an address.
func mayDownloadFrom(u *url.URL) bool {
	return u.Scheme == "https" && strings.HasSuffix(u.Host, downloadsHost)
}

// latest returns the newest full release.
func (c *client) latest(ctx context.Context) (Release, error) {
	body, err := get(ctx, c.check, c.url, maxResponse)
	if err != nil {
		return Release{}, err
	}
	return parse(body, zips[runtime.GOARCH], c.downloads)
}

// parse reads GitHub's answer about a release. zip is the name of the download wanted,
// and downloads is how its address has to start. Anything odd is an error.
func parse(body []byte, zip, downloads string) (Release, error) {
	var answer struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name   string `json:"name"`
			Size   int    `json:"size"`
			Digest string `json:"digest"` // "sha256:" and 64 hex digits
			URL    string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return Release{}, fmt.Errorf("update: reading the latest release: %w", err)
	}
	version, ok := strings.CutPrefix(answer.Tag, "v")
	if !ok || version == "" || strings.Contains(version, "-") || answer.Draft || answer.Prerelease {
		return Release{}, fmt.Errorf("update: %q isn't a full release", answer.Tag)
	}
	for _, asset := range answer.Assets {
		if asset.Name != zip {
			continue
		}
		r := Release{Version: version, url: asset.URL, size: asset.Size}
		digest, ok := strings.CutPrefix(asset.Digest, "sha256:")
		sum, err := hex.DecodeString(digest)
		if !ok || err != nil || len(sum) != len(r.sha256) {
			return Release{}, fmt.Errorf("update: %s has no checksum", zip)
		}
		copy(r.sha256[:], sum)
		if r.size <= 0 || r.size > maxZip {
			return Release{}, fmt.Errorf("update: %s has an odd size, %d", zip, r.size)
		}
		if !strings.HasPrefix(r.url, downloads) {
			return Release{}, fmt.Errorf("update: %s isn't with the other downloads", zip)
		}
		return r, nil
	}
	return Release{}, fmt.Errorf("update: %s has no download for this PC", answer.Tag)
}

// download downloads a release, checks it, and puts its exe in a new temp folder.
func (c *client) download(ctx context.Context, r Release) (exe string, err error) {
	data, err := get(ctx, c.transfer, r.url, r.size)
	if err != nil {
		return "", err
	}
	if len(data) != r.size || sha256.Sum256(data) != r.sha256 {
		return "", errors.New("update: the download is damaged")
	}
	contents, err := unzip(data)
	if err != nil {
		return "", err
	}
	return save(contents)
}

// unzip returns the exe in a release's zip.
func unzip(data []byte) ([]byte, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("update: opening the download: %w", err)
	}
	for _, file := range r.File {
		if file.Name != exeName {
			continue
		}
		f, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("update: opening the download: %w", err)
		}
		defer f.Close()
		return readAtMost(f, maxExe)
	}
	return nil, errors.New("update: there's no exe in the download")
}

// get returns what's at an address. More than limit bytes is an error.
func get(ctx context.Context, c *http.Client, address string, limit int) ([]byte, error) {
	// It says nothing about the user, or which version they have.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: GitHub answered %s", resp.Status)
	}
	return readAtMost(resp.Body, limit)
}

func readAtMost(r io.Reader, limit int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, fmt.Errorf("update: reading: %w", err)
	}
	if len(data) > limit {
		return nil, errors.New("update: there's more than there should be")
	}
	return data, nil
}
