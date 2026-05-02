package httpserver

import (
	"encoding/json"
	"net/http"

	"douyin-live-resolver/pkg/douyinresolver"
)

type Server struct {
	resolver        douyinresolver.Resolver
	resolverFactory func(map[string]string) douyinresolver.Resolver
	capabilities    Capabilities
	static          http.Handler
}

type Capabilities struct {
	ServerCookieDomains []string `json:"server_cookie_domains"`
	BrowserFallback     bool     `json:"browser_fallback"`
	BrowserExecutable   string   `json:"browser_executable,omitempty"`
	AIDiagnostics       bool     `json:"ai_diagnostics"`
}

type ResolveRequest struct {
	Input   string            `json:"input"`
	Cookies map[string]string `json:"cookies,omitempty"`
}

func New(resolver douyinresolver.Resolver, options ...Option) *Server {
	server := &Server{resolver: resolver}
	for _, option := range options {
		option(server)
	}
	return server
}

type Option func(*Server)

func WithStaticDir(dir string) Option {
	return func(s *Server) {
		if dir != "" {
			s.static = spaFileServer(http.Dir(dir))
		}
	}
}

func WithResolverFactory(factory func(map[string]string) douyinresolver.Resolver) Option {
	return func(s *Server) {
		s.resolverFactory = factory
	}
}

func WithCapabilities(capabilities Capabilities) Option {
	return func(s *Server) {
		s.capabilities = capabilities
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /resolve", s.resolve)
	mux.HandleFunc("GET /capabilities", s.capabilitiesHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	if s.static != nil {
		mux.Handle("/", s.static)
	}
	return mux
}

func (s *Server) resolve(w http.ResponseWriter, r *http.Request) {
	var req ResolveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	resolver := s.resolver
	if len(req.Cookies) > 0 && s.resolverFactory != nil {
		resolver = s.resolverFactory(req.Cookies)
	}
	result, err := resolver.Resolve(r.Context(), req.Input)
	if err != nil && result == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	statusCode := http.StatusOK
	if result.Status == douyinresolver.StatusInvalid {
		statusCode = http.StatusBadRequest
	}
	writeJSON(w, statusCode, result)
}

func (s *Server) capabilitiesHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.capabilities)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
