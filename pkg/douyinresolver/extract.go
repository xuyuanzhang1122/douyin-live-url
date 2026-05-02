package douyinresolver

import (
	"net"
	"net/url"
	"regexp"
	"strings"
)

var urlPattern = regexp.MustCompile(`https?://[^\s"'<>]+`)

func ExtractURL(input string) (string, bool) {
	matches := urlPattern.FindAllString(strings.TrimSpace(input), -1)
	for _, raw := range matches {
		cleaned := cleanSharedURL(raw)
		u, err := url.Parse(cleaned)
		if err != nil || u.Scheme == "" || u.Host == "" {
			continue
		}
		host := strings.ToLower(u.Hostname())
		if host == "localhost" || net.ParseIP(host) != nil || host == "v.douyin.com" || host == "live.douyin.com" || host == "www.douyin.com" || strings.Contains(host, "douyin") || strings.Contains(host, "amemv") {
			return cleaned, true
		}
	}
	return "", false
}

func cleanSharedURL(raw string) string {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimRight(cleaned, "，。,.!！?？;；:：)）]】\"'")
	if i := strings.Index(cleaned, "\\n"); i >= 0 {
		cleaned = cleaned[:i]
	}
	return cleaned
}
