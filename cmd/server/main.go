package main

import (
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/pms0602/safeshare/internal/handler"
	webassets "github.com/pms0602/safeshare/web"
)

func main() {
	tmpl, err := template.ParseFS(webassets.Files, "templates/index.html")
	if err != nil {
		log.Fatal(err)
	}

	staticFiles, err := fs.Sub(webassets.Files, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if err := tmpl.Execute(w, nil); err != nil {
			log.Printf("Template error: %v", err)
		}
	})

	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.FS(staticFiles)),
	))

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"service": "SafeShare",
		})
	})

	mux.HandleFunc("/api/upload", handler.UploadHandler)
	mux.HandleFunc("/api/upload-go", handler.BlobUploadHandler)
	mux.HandleFunc("/download/", handler.DownloadHandler)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	log.Printf("SafeShare server started on port %s", port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
