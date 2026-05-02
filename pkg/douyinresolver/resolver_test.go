package douyinresolver

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestResolveDirectLiveURL(t *testing.T) {
	resolver := New()
	got, err := resolver.Resolve(context.Background(), "看这个 https://live.douyin.com/204367137625?room_id=7634552216392600361")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusResolved || got.Source != SourceDirect {
		t.Fatalf("unexpected status/source: %+v", got)
	}
	if got.CanonicalURL != "https://live.douyin.com/204367137625" {
		t.Fatalf("canonical URL = %q", got.CanonicalURL)
	}
}

func TestResolveInvalidInput(t *testing.T) {
	resolver := New()
	got, err := resolver.Resolve(context.Background(), "nothing useful")
	if err == nil {
		t.Fatal("expected error")
	}
	if got == nil || got.Status != StatusInvalid {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestResolveHTTPRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/204367137625?room_id=7634552216392600361", http.StatusFound)
	}))
	defer server.Close()

	resolver := New()
	got, err := resolver.Resolve(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusNeedCookie || got.Source != SourceHTTPRedirect {
		t.Fatalf("unexpected result: %+v", got)
	}
	if got.RoomID != "7634552216392600361" {
		t.Fatalf("room id = %q", got.RoomID)
	}
	if got.CanonicalURL != "" {
		t.Fatalf("canonical URL = %q", got.CanonicalURL)
	}
}

func TestResolveHTTPHTML(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"room_id":"7634552216392600361"}`)
	}))
	defer server.Close()

	resolver := New()
	got, err := resolver.Resolve(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusNeedCookie || got.Source != SourceHTML {
		t.Fatalf("unexpected result: %+v", got)
	}
	if got.CanonicalURL != "" {
		t.Fatalf("canonical URL = %q", got.CanonicalURL)
	}
}

func TestResolveBrowserFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<script>location.href="/jump-by-client-side-script"</script>`)
	}))
	defer server.Close()

	resolver := New(WithBrowserResolver(BrowserResolverFunc(func(ctx context.Context, targetURL string) (*BrowserResult, error) {
		return &BrowserResult{
			FinalURL: "https://live.douyin.com/204367137625?room_id=7634552216392600361",
		}, nil
	})))
	got, err := resolver.Resolve(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusResolved || got.Source != SourceBrowser {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestResolvePartialRoomIDContinuesToBrowser(t *testing.T) {
	called := false
	resolver := New(WithBrowserResolver(BrowserResolverFunc(func(ctx context.Context, targetURL string) (*BrowserResult, error) {
		called = true
		return &BrowserResult{
			FinalURL: "https://live.douyin.com/731323158863?room_id=7634755084068342582",
		}, nil
	})))
	got, err := resolver.Resolve(context.Background(), "https://webcast.amemv.com/douyin/webcast/reflow/7634755084068342582")
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("expected browser resolver to be called after partial room_id parse")
	}
	if got.Status != StatusResolved || got.Source != SourceBrowser {
		t.Fatalf("unexpected result: %+v", got)
	}
	if got.CanonicalURL != "https://live.douyin.com/731323158863" {
		t.Fatalf("canonical URL = %q", got.CanonicalURL)
	}
}

func TestCookiesAreSentForDomain(t *testing.T) {
	var cookieHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookieHeader = r.Header.Get("Cookie")
		fmt.Fprint(w, `{"room_id":"7634552216392600361"}`)
	}))
	defer server.Close()

	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	resolver := New(WithCookies(map[string]string{u.Hostname(): "sessionid=abc"}))
	_, err = resolver.Resolve(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if cookieHeader != "sessionid=abc" {
		t.Fatalf("cookie header = %q", cookieHeader)
	}
}
