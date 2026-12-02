package sub

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const fetchAttempts = 4

func GetWithRetry(ctx context.Context, client *http.Client, url, userAgent string) ([]byte, http.Header, int, error) {
	return GetWithAttempts(ctx, client, url, userAgent, fetchAttempts)
}

func GetWithAttempts(ctx context.Context, client *http.Client, url, userAgent string, attempts int) ([]byte, http.Header, int, error) {
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, nil, 0, lastErr
			case <-time.After(time.Duration(attempt) * 700 * time.Millisecond):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, nil, 0, err
		}
		req.Header.Set("User-Agent", userAgent)
		req.Header.Set("Cache-Control", "no-cache")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize+1))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode >= 500 {
			lastErr = &httpStatusError{resp.StatusCode}
			continue
		}
		return body, resp.Header, resp.StatusCode, nil
	}
	return nil, nil, 0, lastErr
}

type httpStatusError struct{ code int }

func (e *httpStatusError) Error() string { return "HTTP " + http.StatusText(e.code) }

// GetDirectThenVia tries the request directly first and, if that fails and
// via returns a client (the app routes it through the active tunnel), tries
// again through it. Some providers throttle TCP to the bridge that also
// serves the website, while a UDP tunnel through the same bridge still works.
func GetDirectThenVia(ctx context.Context, direct *http.Client, via func() *http.Client, url, userAgent string) ([]byte, http.Header, int, error) {
	body, header, status, err := GetWithAttempts(ctx, direct, url, userAgent, 3)
	if err == nil {
		return body, header, status, nil
	}
	if via == nil {
		return nil, nil, 0, err
	}
	tunnel := via()
	if tunnel == nil {
		return nil, nil, 0, err
	}
	body, header, status, terr := GetWithAttempts(ctx, tunnel, url, userAgent, 2)
	if terr != nil {
		return nil, nil, 0, fmt.Errorf("напрямую: %v; через VPN: %w", err, terr)
	}
	return body, header, status, nil
}
