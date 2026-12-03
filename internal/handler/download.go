package handler

import (
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pms0602/safeshare/internal/service"
)

var validID = regexp.MustCompile(`^[a-f0-9]{32}$`)

func DownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/download/")

	if !validID.MatchString(id) {
		http.NotFound(w, r)
		return
	}

	filePath, err := service.FindFile(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(filePath)+"\"")

	http.ServeFile(w, r, filePath)
}
