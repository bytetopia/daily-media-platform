package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var embeddedFS embed.FS

const fallbackHTML = `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Daily Media Platform</title>
</head>
<body>
  <div id="root">Daily Media Platform</div>
</body>
</html>
`

func Handler() http.Handler {
	distFS, err := fs.Sub(embeddedFS, "dist")
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			serveIndex(w, []byte(fallbackHTML))
		})
	}

	indexBytes, err := fs.ReadFile(distFS, "index.html")
	if err != nil || len(indexBytes) == 0 {
		indexBytes = []byte(fallbackHTML)
	}

	fileServer := http.FileServerFS(distFS)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		cleanPath := path.Clean("/" + r.URL.Path)
		relPath := strings.TrimPrefix(cleanPath, "/")
		if relPath == "" || relPath == "." {
			serveIndex(w, indexBytes)
			return
		}

		if info, statErr := fs.Stat(distFS, relPath); statErr == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}

		serveIndex(w, indexBytes)
	})
}

func serveIndex(w http.ResponseWriter, html []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(html)
}
