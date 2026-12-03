package sub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const maxBodySize = 1 << 20

type ProfileInfo struct {
	Upload    int64  `json:"upload"`
	Download  int64  `json:"download"`
	Total     int64  `json:"total"`
	Expiry    int64  `json:"expiry"`
	Username  string `json:"username,omitempty"`
	Plan      string `json:"plan,omitempty"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

type Result struct {
	URL     string       `json:"url"`
	Servers []Server     `json:"servers"`
	Profile *ProfileInfo `json:"profile,omitempty"`
}

var apexHost = regexp.MustCompile(`(?i)^https://redpillcloud\.ru(/|$)`)

func NormalizeURL(u string) string {
	return apexHost.ReplaceAllString(strings.TrimSpace(u), "https://www.redpillcloud.ru$1")
}

type Client struct {
	HTTP      *http.Client
	UserAgent string
	// Via, when set, returns a client that goes through the active tunnel
	// (nil when disconnected); used if the direct request fails.
	Via func() *http.Client
}

func NewClient(userAgent string) *Client {
	return &Client{HTTP: &http.Client{Timeout: 20 * time.Second}, UserAgent: userAgent}
}

func (c *Client) Import(ctx context.Context, input string) (Result, error) {
	input = strings.TrimSpace(input)
	if IsDirectLink(input) {
		var servers []Server
		for i, line := range strings.Split(input, "\n") {
			if s, err := ParseLink(strings.TrimSpace(line), i); err == nil {
				servers = append(servers, s)
			}
		}
		if len(servers) == 0 {
			return Result{}, errors.New("не удалось разобрать ссылку")
		}
		return Result{URL: input, Servers: servers}, nil
	}
	if _, err := url.ParseRequestURI(input); err != nil || !strings.HasPrefix(input, "http") {
		return Result{}, errors.New("это не ссылка подписки и не ключ vpn://")
	}
	return c.Fetch(ctx, input)
}

func (c *Client) Fetch(ctx context.Context, subURL string) (Result, error) {
	body, header, status, err := GetDirectThenVia(ctx, c.HTTP, c.Via, NormalizeURL(subURL), c.UserAgent)
	if err != nil {
		return Result{}, unavailable(err)
	}
	if status != http.StatusOK {
		return Result{}, fmt.Errorf("подписка ответила HTTP %d", status)
	}
	if len(body) > maxBodySize {
		return Result{}, errors.New("подписка слишком большая")
	}
	servers := ParseBody(string(body))
	if len(servers) == 0 {
		return Result{}, errors.New("в подписке нет поддерживаемых серверов")
	}
	return Result{URL: subURL, Servers: servers, Profile: profileFrom(header, string(body))}, nil
}

// unavailable words a failed download for the user. The address is left out:
// it is the key to the subscription and ends up on screenshots.
func unavailable(err error) error {
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return errors.New("подписка недоступна: сервер не ответил вовремя. Если включён другой VPN или прокси, выключите его и попробуйте ещё раз, либо смените сеть")
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	return fmt.Errorf("подписка недоступна: %w", err)
}

func profileFrom(h http.Header, body string) *ProfileInfo {
	info := parseProfileInfoHeader(h.Get("profile-info"))
	usage := parseUserinfo(h.Get("subscription-userinfo"))
	if usage == nil {
		if _, rest, ok := strings.Cut(body, "#subscription-userinfo:"); ok {
			line, _, _ := strings.Cut(rest, "\n")
			usage = parseUserinfo(line)
		}
	}
	switch {
	case info == nil:
		return usage
	case usage != nil && info.Expiry <= 0 && info.Total <= 0:
		info.Upload, info.Download, info.Total, info.Expiry = usage.Upload, usage.Download, usage.Total, usage.Expiry
	}
	return info
}

func parseUserinfo(v string) *ProfileInfo {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	f := map[string]int64{}
	for _, part := range strings.Split(v, ";") {
		k, val, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		n, _ := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
		f[strings.ToLower(strings.TrimSpace(k))] = n
	}
	if len(f) == 0 {
		return nil
	}
	return &ProfileInfo{Upload: f["upload"], Download: f["download"], Total: f["total"], Expiry: f["expire"]}
}

func parseProfileInfoHeader(v string) *ProfileInfo {
	if v == "" {
		return nil
	}
	var raw struct {
		Upload    int64  `json:"upload"`
		Download  int64  `json:"download"`
		Total     int64  `json:"total"`
		Expiry    int64  `json:"expiry"`
		Username  string `json:"username"`
		Tariff    string `json:"tariff"`
		Plan      string `json:"plan"`
		ExpiresAt string `json:"expires_at"`
	}
	if json.Unmarshal([]byte(v), &raw) != nil {
		dec, err := url.QueryUnescape(v)
		if err != nil || json.Unmarshal([]byte(dec), &raw) != nil {
			return nil
		}
	}
	return &ProfileInfo{
		Upload: raw.Upload, Download: raw.Download, Total: raw.Total, Expiry: raw.Expiry,
		Username: raw.Username, Plan: firstNonEmpty(raw.Tariff, raw.Plan), ExpiresAt: raw.ExpiresAt,
	}
}
