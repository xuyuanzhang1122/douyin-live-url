package douyinresolver

import (
	"net/url"
	"testing"
)

func TestParseLiveURL(t *testing.T) {
	raw := "https://live.douyin.com/204367137625?room_id=7634552216392600361&enter_from_merge=web_share_link"
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	got := parseLiveURL(u, SourceDirect)
	if got.WebRoomID != "204367137625" {
		t.Fatalf("web room id = %q", got.WebRoomID)
	}
	if got.RoomID != "7634552216392600361" {
		t.Fatalf("room id = %q", got.RoomID)
	}
	if got.CanonicalURL != "https://live.douyin.com/204367137625" {
		t.Fatalf("canonical URL = %q", got.CanonicalURL)
	}
	if got.Status != StatusResolved {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestParseReflowURL(t *testing.T) {
	raw := "https://webcast.amemv.com/douyin/webcast/reflow/7634552216392600361"
	got, ok := parseURL(raw, SourceDirect)
	if !ok {
		t.Fatal("expected reflow URL to parse")
	}
	if got.RoomID != "7634552216392600361" {
		t.Fatalf("room id = %q", got.RoomID)
	}
	if got.CanonicalURL != "" {
		t.Fatalf("canonical URL = %q", got.CanonicalURL)
	}
	if got.Status != StatusNeedCookie {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestParseHTMLRoomID(t *testing.T) {
	got, ok := parseHTML(`{"room_id":"7634552216392600361"}`, SourceHTML)
	if !ok {
		t.Fatal("expected room id from html")
	}
	if got.RoomID != "7634552216392600361" {
		t.Fatalf("room id = %q", got.RoomID)
	}
	if got.CanonicalURL != "" {
		t.Fatalf("canonical URL = %q", got.CanonicalURL)
	}
	if got.Status != StatusNeedCookie {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestParseHTMLLiveURL(t *testing.T) {
	body := `window.__INIT__={"url":"https:\/\/live.douyin.com\/204367137625?room_id=7634552216392600361"}`
	got, ok := parseHTML(body, SourceHTML)
	if !ok {
		t.Fatal("expected live URL from html")
	}
	if got.WebRoomID != "204367137625" || got.RoomID != "7634552216392600361" {
		t.Fatalf("unexpected result: %+v", got)
	}
	if got.CanonicalURL != "https://live.douyin.com/204367137625" {
		t.Fatalf("canonical URL = %q", got.CanonicalURL)
	}
}
