package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"

	"douyin-live-resolver/internal/httpserver"
	"douyin-live-resolver/pkg/douyinresolver"
)

func main() {
	var (
		listen     = flag.String("listen", "", "serve HTTP API on this address, for example :8080")
		uiDir      = flag.String("ui-dir", "web/dist", "static Web UI directory used with -listen")
		cookieFlag = flag.String("cookie", "", "cookie in domain=value form; repeat domains with comma")
		browserCmd = flag.String("browser-cmd", "", "external browser resolver command; it receives the URL as last arg and returns JSON")
	)
	flag.Parse()

	baseCookies := parseCookies(*cookieFlag)
	browser, browserEnabled := browserResolver(baseCookies, *browserCmd)
	options := []douyinresolver.Option{
		douyinresolver.WithCookies(baseCookies),
	}
	if browserEnabled {
		options = append(options, douyinresolver.WithBrowserResolver(browser))
	}
	resolver := douyinresolver.New(options...)

	if *listen != "" {
		fmt.Fprintf(os.Stderr, "dyresolve listening on %s\n", *listen)
		fmt.Fprintf(os.Stderr, "web UI: %s\n", displayURL(*listen))
		server := httpserver.New(
			resolver,
			httpserver.WithStaticDir(*uiDir),
			httpserver.WithCapabilities(httpserver.Capabilities{
				ServerCookieDomains: cookieDomains(baseCookies),
				BrowserFallback:     browserEnabled,
				BrowserExecutable:   browserExecutableLabel(*browserCmd),
				AIDiagnostics:       false,
			}),
			httpserver.WithResolverFactory(func(requestCookies map[string]string) douyinresolver.Resolver {
				merged := mergeCookies(baseCookies, requestCookies)
				requestBrowser, requestBrowserEnabled := browserResolver(merged, *browserCmd)
				requestOptions := []douyinresolver.Option{douyinresolver.WithCookies(merged)}
				if requestBrowserEnabled {
					requestOptions = append(requestOptions, douyinresolver.WithBrowserResolver(requestBrowser))
				}
				return douyinresolver.New(requestOptions...)
			}),
		)
		if err := http.ListenAndServe(*listen, server.Handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	input := strings.Join(flag.Args(), " ")
	if input == "" {
		fmt.Fprintln(os.Stderr, "usage: dyresolve [flags] <douyin share text or URL>")
		os.Exit(2)
	}
	result, err := resolver.Resolve(context.Background(), input)
	if err != nil && result == nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if result.Status != douyinresolver.StatusResolved {
		os.Exit(1)
	}
}

func browserResolver(cookies map[string]string, browserCmd string) (douyinresolver.BrowserResolver, bool) {
	if strings.TrimSpace(browserCmd) != "" {
		return douyinresolver.CommandBrowserResolver{Command: browserCmd}, true
	}
	resolver := douyinresolver.NewHeadlessBrowserResolver(cookies)
	return resolver, resolver.BrowserExe != ""
}

func browserExecutableLabel(browserCmd string) string {
	if strings.TrimSpace(browserCmd) != "" {
		return browserCmd
	}
	return douyinresolver.DetectBrowserPath()
}

func mergeCookies(base map[string]string, override map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(override))
	for domain, value := range base {
		merged[domain] = value
	}
	for domain, value := range override {
		if strings.TrimSpace(domain) == "" || strings.TrimSpace(value) == "" {
			continue
		}
		merged[strings.TrimSpace(domain)] = strings.TrimSpace(value)
	}
	return merged
}

func cookieDomains(cookies map[string]string) []string {
	domains := make([]string, 0, len(cookies))
	for domain := range cookies {
		domains = append(domains, domain)
	}
	return domains
}

func parseCookies(raw string) map[string]string {
	cookies := make(map[string]string)
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		domain, value, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		cookies[strings.TrimSpace(domain)] = strings.TrimSpace(value)
	}
	return cookies
}

func displayURL(listen string) string {
	switch {
	case listen == "":
		return ""
	case strings.HasPrefix(listen, ":"):
		return "http://127.0.0.1" + listen
	case strings.HasPrefix(listen, "0.0.0.0:"):
		return "http://127.0.0.1:" + strings.TrimPrefix(listen, "0.0.0.0:")
	case strings.HasPrefix(listen, "[::]:"):
		return "http://127.0.0.1:" + strings.TrimPrefix(listen, "[::]:")
	default:
		return "http://" + listen
	}
}
