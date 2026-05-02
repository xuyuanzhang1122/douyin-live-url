package douyinresolver

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

type HeadlessBrowserResolver struct {
	Cookies    map[string]string
	Timeout    time.Duration
	BrowserExe string
}

func NewHeadlessBrowserResolver(cookies map[string]string) *HeadlessBrowserResolver {
	copied := make(map[string]string, len(cookies))
	for domain, cookie := range cookies {
		copied[domain] = cookie
	}
	return &HeadlessBrowserResolver{
		Cookies:    copied,
		Timeout:    30 * time.Second,
		BrowserExe: DetectBrowserPath(),
	}
}

func (r *HeadlessBrowserResolver) Resolve(ctx context.Context, targetURL string) (*BrowserResult, error) {
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	allocatorOptions := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.UserAgent(desktopUserAgent),
		chromedp.WindowSize(1365, 900),
	)
	if r.BrowserExe != "" {
		allocatorOptions = append(allocatorOptions, chromedp.ExecPath(r.BrowserExe))
	}

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, allocatorOptions...)
	defer cancelAlloc()

	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	var finalURL string
	var html string
	if err := chromedp.Run(browserCtx,
		network.Enable(),
		injectBrowserCookies(r.Cookies),
		chromedp.Navigate(targetURL),
		chromedp.Sleep(3*time.Second),
		chromedp.Location(&finalURL),
		chromedp.OuterHTML("html", &html, chromedp.ByQuery),
	); err != nil {
		return nil, fmt.Errorf("headless browser resolve failed: %w", err)
	}
	return &BrowserResult{FinalURL: finalURL, HTML: html}, nil
}

func injectBrowserCookies(cookies map[string]string) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		for domain, rawCookie := range cookies {
			for _, targetDomain := range browserCookieDomains(domain) {
				for _, pair := range parseCookieHeader(rawCookie) {
					err := network.SetCookie(pair.name, pair.value).
						WithDomain(targetDomain).
						WithPath("/").
						WithSecure(true).
						Do(ctx)
					if err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

type cookiePair struct {
	name  string
	value string
}

func parseCookieHeader(raw string) []cookiePair {
	parts := strings.Split(raw, ";")
	pairs := make([]cookiePair, 0, len(parts))
	for _, part := range parts {
		name, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok || name == "" {
			continue
		}
		lowerName := strings.ToLower(name)
		if lowerName == "path" || lowerName == "domain" || lowerName == "expires" || lowerName == "max-age" || lowerName == "samesite" || lowerName == "secure" || lowerName == "httponly" {
			continue
		}
		pairs = append(pairs, cookiePair{name: name, value: value})
	}
	return pairs
}

func browserCookieDomains(domain string) []string {
	normalized := strings.Trim(strings.ToLower(strings.TrimSpace(domain)), ".")
	if normalized == "" {
		normalized = "live.douyin.com"
	}
	domains := []string{normalized}
	if strings.HasSuffix(normalized, ".douyin.com") {
		domains = append(domains, ".douyin.com")
	}
	return uniqueStrings(domains)
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func DetectBrowserPath() string {
	for _, name := range []string{"chrome", "chrome.exe", "google-chrome", "chromium", "chromium-browser", "msedge", "msedge.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}

	candidates := browserPathCandidates()
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func browserPathCandidates() []string {
	switch runtime.GOOS {
	case "windows":
		programFiles := os.Getenv("ProgramFiles")
		programFilesX86 := os.Getenv("ProgramFiles(x86)")
		localAppData := os.Getenv("LOCALAPPDATA")
		return []string{
			filepath.Join(programFiles, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(programFilesX86, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(programFiles, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(programFilesX86, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(localAppData, "Google", "Chrome", "Application", "chrome.exe"),
		}
	case "darwin":
		return []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	default:
		return []string{
			"/usr/bin/google-chrome",
			"/usr/bin/chromium",
			"/usr/bin/chromium-browser",
			"/usr/bin/microsoft-edge",
		}
	}
}
