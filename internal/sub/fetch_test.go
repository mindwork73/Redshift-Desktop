package sub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchErrorHidesTheLink(t *testing.T) {
	done := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-done }))
	defer slow.Close()
	defer close(done)
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	for name, base := range map[string]string{"не ответил": slow.URL, "недоступна": dead.URL} {
		c := &Client{HTTP: &http.Client{Timeout: 100 * time.Millisecond}}
		_, err := c.Fetch(context.Background(), base+"/sub/SECRET")
		if err == nil || strings.Contains(err.Error(), "SECRET") || !strings.Contains(err.Error(), name) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
