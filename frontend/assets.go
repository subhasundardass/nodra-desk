package frontend

import (
	"embed"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist/client
var embedded embed.FS

func Assets() fs.FS {
	assets, err := fs.Sub(embedded, "dist/client")
	if err != nil {
		panic(err)
	}
	return assets
}

// Handler serves the generated TanStack Start SPA to Wails. Client-side routes
// fall back to the generated index shell, while missing asset files remain 404s.
func Handler() http.Handler {
	assets := Assets()
	files := http.FileServer(http.FS(assets))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}

		if _, err := fs.Stat(assets, name); errors.Is(err, fs.ErrNotExist) && path.Ext(name) == "" {
			r = r.Clone(r.Context())
			url := *r.URL
			url.Path = "/index.html"
			r.URL = &url
		}

		files.ServeHTTP(w, r)
	})
}
