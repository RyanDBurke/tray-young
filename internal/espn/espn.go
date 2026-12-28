// Package espn gets NBA games from ESPN's scoreboard feed. The feed is
// unofficial and can change without notice, so nothing outside this package
// knows its format.
package espn

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/RyanDBurke/tray-young/internal/games"
)

const (
	scoreboardURL = "https://site.api.espn.com/apis/site/v2/sports/basketball/nba/scoreboard"

	// timeout covers a whole request, including reading the response.
	timeout = 15 * time.Second

	// maxResponse is far above the usual 200 KB or so for a busy night.
	maxResponse = 10 << 20 // 10 MB
)

// Client gets games from ESPN. Make one with NewClient.
type Client struct {
	url  string
	http *http.Client
}

// NewClient returns a Client for the real feed.
func NewClient() *Client {
	// Connect again for each request. A connection can die without a word while
	// the computer sleeps, and over HTTP/2 Go can keep trying to use it, so
	// every refresh would time out.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true

	return &Client{url: scoreboardURL, http: &http.Client{
		Timeout:   timeout,
		Transport: transport,
		// Don't follow redirects, so the app only ever contacts ESPN's
		// scoreboard. A redirect then fails like any other bad status.
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

// Games returns the games on a date, in the feed's order. Only day's year,
// month and day count. ESPN's dates are Eastern, so a 10:30 PM game in Los
// Angeles is on the date it is in New York.
//
// skipped is how many games were left out because they couldn't be read. If
// none could be, that's an error instead.
func (c *Client) Games(ctx context.Context, day time.Time) (list []games.Game, skipped int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url+"?dates="+day.Format("20060102"), nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("espn: scoreboard answered %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return nil, 0, fmt.Errorf("espn: reading the scoreboard: %w", err)
	}
	return parse(body)
}
