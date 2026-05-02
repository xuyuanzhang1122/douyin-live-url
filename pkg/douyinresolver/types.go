package douyinresolver

import (
	"context"
	"errors"
)

const (
	StatusResolved   = "resolved"
	StatusLiveEnded  = "live_ended"
	StatusNeedCookie = "need_cookie"
	StatusBlocked    = "blocked"
	StatusInvalid    = "invalid"

	SourceDirect       = "direct"
	SourceHTTPRedirect = "http_redirect"
	SourceHTML         = "html"
	SourceBrowser      = "browser"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrBrowserUnavailable = errors.New("browser resolver unavailable")
)

type Resolver interface {
	Resolve(ctx context.Context, input string) (*Result, error)
}

type Result struct {
	OriginalInput string `json:"original_input"`
	ExtractedURL  string `json:"extracted_url"`
	CanonicalURL  string `json:"canonical_url"`
	WebRoomID     string `json:"web_room_id"`
	RoomID        string `json:"room_id"`
	Status        string `json:"status"`
	Source        string `json:"source"`
	RawFinalURL   string `json:"raw_final_url"`
	ErrorReason   string `json:"error_reason,omitempty"`
	AnchorName    string `json:"anchor_name,omitempty"`
}

type BrowserResolver interface {
	Resolve(ctx context.Context, targetURL string) (*BrowserResult, error)
}

type BrowserResult struct {
	FinalURL string
	HTML     string
}

type BrowserResolverFunc func(ctx context.Context, targetURL string) (*BrowserResult, error)

func (fn BrowserResolverFunc) Resolve(ctx context.Context, targetURL string) (*BrowserResult, error) {
	return fn(ctx, targetURL)
}
