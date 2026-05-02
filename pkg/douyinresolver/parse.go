package douyinresolver

import (
	"html"
	"net/url"
	"regexp"
	"strings"
)

var (
	roomIDPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)["']room_id["']\s*[:=]\s*["']?([0-9]{8,})`),
		regexp.MustCompile(`(?i)room_id=([0-9]{8,})`),
		regexp.MustCompile(`(?i)roomId["']?\s*[:=]\s*["']?([0-9]{8,})`),
		regexp.MustCompile(`(?i)webcast/reflow/([0-9]{8,})`),
	}
	liveURLPattern  = regexp.MustCompile(`https?:\\?/\\?/live\.douyin\.com\\?/([0-9A-Za-z_-]+)(?:\?[^"'<>\s]*)?`)
	anchorNameRegex = regexp.MustCompile(`【([^】]+)】正在直播`)
)

func parseURL(raw string, source string) (*Result, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, false
	}

	host := strings.ToLower(u.Hostname())
	switch {
	case host == "live.douyin.com":
		return parseLiveURL(u, source), true
	case strings.Contains(host, "amemv") && strings.Contains(u.Path, "/webcast/reflow/"):
		roomID := lastPathSegment(u.Path)
		res := partialRoomResult(roomID, source)
		res.RawFinalURL = raw
		return res, roomID != ""
	default:
		if roomID := u.Query().Get("room_id"); roomID != "" {
			res := partialRoomResult(roomID, source)
			res.RawFinalURL = raw
			return res, true
		}
	}
	return nil, false
}

func parseLiveURL(u *url.URL, source string) *Result {
	webRoomID := strings.Trim(strings.TrimPrefix(u.EscapedPath(), "/"), "/")
	if unescaped, err := url.PathUnescape(webRoomID); err == nil {
		webRoomID = unescaped
	}
	roomID := u.Query().Get("room_id")
	return &Result{
		CanonicalURL: canonicalLiveURL(webRoomID, roomID),
		WebRoomID:    webRoomID,
		RoomID:       roomID,
		Status:       StatusResolved,
		Source:       source,
		RawFinalURL:  u.String(),
	}
}

func parseHTML(body string, source string) (*Result, bool) {
	unescaped := html.UnescapeString(strings.ReplaceAll(body, `\/`, `/`))
	if match := liveURLPattern.FindStringSubmatch(unescaped); len(match) > 1 {
		raw := strings.ReplaceAll(match[0], `\`, "")
		if res, ok := parseURL(raw, source); ok {
			return res, true
		}
	}
	for _, pattern := range roomIDPatterns {
		if match := pattern.FindStringSubmatch(unescaped); len(match) > 1 {
			roomID := match[1]
			return partialRoomResult(roomID, source), true
		}
	}
	return nil, false
}

func canonicalLiveURL(webRoomID string, roomID string) string {
	if webRoomID == "" {
		return ""
	}
	u := &url.URL{
		Scheme: "https",
		Host:   "live.douyin.com",
		Path:   "/" + webRoomID,
	}
	return u.String()
}

func partialRoomResult(roomID string, source string) *Result {
	return &Result{
		RoomID:      roomID,
		Status:      StatusNeedCookie,
		Source:      source,
		ErrorReason: "只解析到 room_id，尚未拿到 live.douyin.com 的 web_room_id；请提供 Cookie 或启用浏览器兜底后重试。",
	}
}

func lastPathSegment(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

func extractAnchorName(input string) string {
	match := anchorNameRegex.FindStringSubmatch(input)
	if len(match) > 1 {
		return strings.TrimSpace(match[1])
	}
	return ""
}
