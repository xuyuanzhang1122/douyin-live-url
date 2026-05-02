package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"douyin-live-resolver/pkg/douyinresolver"
)

type fakeResolver struct{}

func (fakeResolver) Resolve(ctx context.Context, input string) (*douyinresolver.Result, error) {
	return &douyinresolver.Result{
		OriginalInput: input,
		Status:        douyinresolver.StatusResolved,
		CanonicalURL:  "https://live.douyin.com/204367137625?room_id=7634552216392600361",
		RoomID:        "7634552216392600361",
	}, nil
}

type cookieAwareResolver struct {
	cookies map[string]string
}

func (r cookieAwareResolver) Resolve(ctx context.Context, input string) (*douyinresolver.Result, error) {
	return &douyinresolver.Result{
		OriginalInput: input,
		Status:        douyinresolver.StatusResolved,
		AnchorName:    r.cookies["live.douyin.com"],
	}, nil
}

func TestResolveEndpoint(t *testing.T) {
	body, err := json.Marshal(ResolveRequest{Input: "share"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/resolve", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	New(fakeResolver{}).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var got douyinresolver.Result
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.RoomID != "7634552216392600361" {
		t.Fatalf("room id = %q", got.RoomID)
	}
}

func TestResolveEndpointUsesRequestCookies(t *testing.T) {
	body := []byte(`{"input":"share","cookies":{"live.douyin.com":"sessionid=abc"}}`)
	req := httptest.NewRequest(http.MethodPost, "/resolve", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	New(fakeResolver{}, WithResolverFactory(func(cookies map[string]string) douyinresolver.Resolver {
		return cookieAwareResolver{cookies: cookies}
	})).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var got douyinresolver.Result
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.AnchorName != "sessionid=abc" {
		t.Fatalf("cookie was not passed to resolver: %+v", got)
	}
}

func TestResolveEndpointPassesRequestCookiesToHTTPResolver(t *testing.T) {
	var upstreamCookie string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCookie = r.Header.Get("Cookie")
		w.Write([]byte(`{"room_id":"7634552216392600361"}`))
	}))
	defer upstream.Close()

	body := []byte(`{"input":"` + upstream.URL + `","cookies":{"127.0.0.1":"sessionid=abc; ttwid=xyz"}}`)
	req := httptest.NewRequest(http.MethodPost, "/resolve", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	New(douyinresolver.New(), WithResolverFactory(func(cookies map[string]string) douyinresolver.Resolver {
		return douyinresolver.New(douyinresolver.WithCookies(cookies))
	})).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(upstreamCookie, "sessionid=abc") || !strings.Contains(upstreamCookie, "ttwid=xyz") {
		t.Fatalf("upstream cookie header = %q", upstreamCookie)
	}
}

func TestCapabilitiesEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/capabilities", nil)
	rec := httptest.NewRecorder()

	New(fakeResolver{}, WithCapabilities(Capabilities{
		ServerCookieDomains: []string{"live.douyin.com"},
		BrowserFallback:     true,
		AIDiagnostics:       false,
	})).Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got Capabilities
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if !got.BrowserFallback || len(got.ServerCookieDomains) != 1 || got.ServerCookieDomains[0] != "live.douyin.com" {
		t.Fatalf("unexpected capabilities: %+v", got)
	}
}
