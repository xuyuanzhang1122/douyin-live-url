package douyinresolver

import "testing"

func TestParseCookieHeader(t *testing.T) {
	got := parseCookieHeader("sessionid=abc; Path=/; ttwid=xyz; HttpOnly; passport_csrf_token=token")
	if len(got) != 3 {
		t.Fatalf("cookie pairs = %+v", got)
	}
	if got[0].name != "sessionid" || got[0].value != "abc" {
		t.Fatalf("first cookie = %+v", got[0])
	}
	if got[1].name != "ttwid" || got[1].value != "xyz" {
		t.Fatalf("second cookie = %+v", got[1])
	}
	if got[2].name != "passport_csrf_token" || got[2].value != "token" {
		t.Fatalf("third cookie = %+v", got[2])
	}
}

func TestBrowserCookieDomains(t *testing.T) {
	got := browserCookieDomains("live.douyin.com")
	if len(got) != 2 {
		t.Fatalf("domains = %+v", got)
	}
	if got[0] != "live.douyin.com" || got[1] != ".douyin.com" {
		t.Fatalf("domains = %+v", got)
	}
}
