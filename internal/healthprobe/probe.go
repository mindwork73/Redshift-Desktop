// Package healthprobe tests data transfer through the caller's HTTP client.
package healthprobe

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Target struct {
	URL    string
	Status int
}

var DefaultTargets = []Target{
	{URL: "https://www.gstatic.com/generate_204", Status: http.StatusNoContent},
	{URL: "https://www.cloudflare.com/cdn-cgi/trace", Status: http.StatusOK},
}

// First runs independent checks in parallel, succeeds on the first valid
// response and cancels the rest. The caller controls the overall timeout.
func First(ctx context.Context, client *http.Client, targets []Target) (time.Duration, error) {
	if len(targets) == 0 {
		return 0, errors.New("no health targets")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	safeClient := *client
	safeClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	type result struct {
		duration time.Duration
		err      error
	}
	results := make(chan result, len(targets))
	for _, target := range targets {
		go func(t Target) {
			start := time.Now()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
			if err == nil {
				var resp *http.Response
				resp, err = safeClient.Do(req)
				if err == nil {
					resp.Body.Close()
					if (t.Status == 0 && resp.StatusCode >= 400) || (t.Status != 0 && resp.StatusCode != t.Status) {
						err = fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
					}
				}
			}
			results <- result{time.Since(start), err}
		}(target)
	}
	var last error
	for range targets {
		select {
		case r := <-results:
			if r.err == nil {
				return r.duration, nil
			}
			last = r.err
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	return 0, fmt.Errorf("all health targets failed: %w", last)
}
