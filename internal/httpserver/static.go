package httpserver

import (
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
)

func spaFileServer(fs http.FileSystem) http.Handler {
	fileServer := http.FileServer(fs)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fileServer.ServeHTTP(w, r)
			return
		}
		cleaned := path.Clean("/" + r.URL.Path)
		if strings.HasPrefix(cleaned, "/api/") {
			http.NotFound(w, r)
			return
		}
		file, err := fs.Open(strings.TrimPrefix(cleaned, "/"))
		if err == nil {
			_ = file.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		if !os.IsNotExist(err) {
			http.Error(w, "static file error", http.StatusInternalServerError)
			return
		}
		r2 := new(http.Request)
		*r2 = *r
		r2.URL = cloneURL(r.URL)
		r2.URL.Path = "/"
		fileServer.ServeHTTP(w, r2)
	})
}

func cloneURL(in *url.URL) *url.URL {
	out := *in
	return &out
}
