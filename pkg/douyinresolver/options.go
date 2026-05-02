package douyinresolver

import (
	"net/http"
	"time"
)

type Option func(*ResolverImpl)

func WithHTTPClient(client *http.Client) Option {
	return func(r *ResolverImpl) {
		if client != nil {
			r.client = client
		}
	}
}

func WithBrowserResolver(browser BrowserResolver) Option {
	return func(r *ResolverImpl) {
		r.browser = browser
	}
}

func WithCookies(cookies map[string]string) Option {
	return func(r *ResolverImpl) {
		for domain, value := range cookies {
			if domain == "" || value == "" {
				continue
			}
			r.cookies[domain] = value
		}
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(r *ResolverImpl) {
		if timeout > 0 {
			r.timeout = timeout
		}
	}
}
