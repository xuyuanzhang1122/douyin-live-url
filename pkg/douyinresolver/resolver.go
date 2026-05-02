package douyinresolver

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const desktopUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

type ResolverImpl struct {
	client  *http.Client
	browser BrowserResolver
	cookies map[string]string
	timeout time.Duration
}

func New(options ...Option) *ResolverImpl {
	r := &ResolverImpl{
		client: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
		cookies: make(map[string]string),
		timeout: 20 * time.Second,
	}
	for _, option := range options {
		option(r)
	}
	return r
}

func (r *ResolverImpl) Resolve(ctx context.Context, input string) (*Result, error) {
	anchorName := extractAnchorName(input)
	extracted, ok := ExtractURL(input)
	if !ok {
		return &Result{
			OriginalInput: input,
			Status:        StatusInvalid,
			ErrorReason:   "no douyin URL found in input",
			AnchorName:    anchorName,
		}, ErrInvalidInput
	}

	base := &Result{
		OriginalInput: input,
		ExtractedURL:  extracted,
		AnchorName:    anchorName,
	}

	var partial *Result
	if res, ok := parseURL(extracted, SourceDirect); ok {
		mergeBase(res, base)
		if res.Status == StatusResolved {
			return res, nil
		}
		partial = res
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	if r.browser != nil {
		browserResult, err := r.browser.Resolve(ctx, extracted)
		if err == nil && browserResult != nil {
			if res, ok := parseURL(browserResult.FinalURL, SourceBrowser); ok {
				mergeBase(res, base)
				if res.Status == StatusResolved {
					return res, nil
				}
				partial = res
			}
			if res, ok := parseHTML(browserResult.HTML, SourceBrowser); ok {
				res.RawFinalURL = browserResult.FinalURL
				mergeBase(res, base)
				if res.Status == StatusResolved {
					return res, nil
				}
				partial = res
			}
		}
		if partial != nil {
			return partial, nil
		}
		return &Result{
			OriginalInput: input,
			ExtractedURL:  extracted,
			Status:        StatusBlocked,
			Source:        SourceBrowser,
			ErrorReason:   "无头浏览器解析失败，请确认 Chrome/Edge 可用，Cookie 有效，或链接未触发验证。",
			AnchorName:    anchorName,
		}, nil
	}

	if res, err := r.resolveHTTP(ctx, extracted); err == nil && res != nil {
		mergeBase(res, base)
		if res.Status == StatusResolved {
			return res, nil
		}
		partial = res
	}

	if partial != nil {
		return partial, nil
	}

	return &Result{
		OriginalInput: input,
		ExtractedURL:  extracted,
		Status:        StatusBlocked,
		Source:        SourceHTTPRedirect,
		ErrorReason:   "could not resolve Douyin share URL; cookie or browser fallback may be required",
		AnchorName:    anchorName,
	}, nil
}

func (r *ResolverImpl) resolveHTTP(ctx context.Context, target string) (*Result, error) {
	current := target
	for i := 0; i < 10; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, current, nil)
		if err != nil {
			return nil, err
		}
		r.decorateRequest(req)

		resp, err := r.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if location := resp.Header.Get("Location"); location != "" {
			next, err := resolveLocation(current, location)
			if err != nil {
				return nil, err
			}
			if res, ok := parseURL(next, SourceHTTPRedirect); ok {
				res.RawFinalURL = next
				return res, nil
			}
			current = next
			continue
		}

		finalURL := resp.Request.URL.String()
		if res, ok := parseURL(finalURL, SourceHTTPRedirect); ok {
			res.RawFinalURL = finalURL
			return res, nil
		}

		limited := io.LimitReader(resp.Body, 2<<20)
		body, err := io.ReadAll(limited)
		if err != nil {
			return nil, err
		}
		text := string(body)
		if status := classifyHTTPFailure(resp.StatusCode, text); status != "" {
			return &Result{Status: status, Source: SourceHTTPRedirect, RawFinalURL: finalURL, ErrorReason: http.StatusText(resp.StatusCode)}, nil
		}
		if res, ok := parseHTML(text, SourceHTML); ok {
			res.RawFinalURL = finalURL
			return res, nil
		}
		return nil, fmt.Errorf("no room id in HTTP response from %s", finalURL)
	}
	return nil, fmt.Errorf("too many redirects")
}

func (r *ResolverImpl) decorateRequest(req *http.Request) {
	req.Header.Set("User-Agent", desktopUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	if cookie := r.cookieForHost(req.URL.Hostname()); cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
}

func (r *ResolverImpl) cookieForHost(host string) string {
	host = strings.ToLower(host)
	if cookie := r.cookies[host]; cookie != "" {
		return cookie
	}
	for domain, cookie := range r.cookies {
		domain = strings.TrimPrefix(strings.ToLower(domain), ".")
		if strings.HasSuffix(host, domain) {
			return cookie
		}
	}
	return ""
}

func resolveLocation(baseURL string, location string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	next, err := url.Parse(location)
	if err != nil {
		return "", err
	}
	return base.ResolveReference(next).String(), nil
}

func classifyHTTPFailure(statusCode int, body string) string {
	lower := strings.ToLower(body)
	switch {
	case statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden:
		return StatusNeedCookie
	case statusCode == http.StatusTooManyRequests:
		return StatusBlocked
	case strings.Contains(lower, "captcha") || strings.Contains(lower, "verify") || strings.Contains(body, "验证"):
		return StatusBlocked
	case strings.Contains(body, "直播已结束") || strings.Contains(lower, "live ended"):
		return StatusLiveEnded
	}
	return ""
}

func mergeBase(dst *Result, base *Result) {
	dst.OriginalInput = base.OriginalInput
	dst.ExtractedURL = base.ExtractedURL
	if dst.AnchorName == "" {
		dst.AnchorName = base.AnchorName
	}
}
