package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"

	"github.com/pms0602/safeshare/internal/handler"
)

func main() {
	tmpl, err := template.ParseFiles("web/templates/index.html")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// 메인 웹 페이지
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

	// CSS 및 JavaScript 파일
	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("web/static")),
	))

	// 서버 상태 확인 API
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

	// 파일 업로드 API
	mux.HandleFunc("/api/upload", handler.UploadHandler)

	// 파일 다운로드
	mux.HandleFunc("/download/", handler.DownloadHandler)

	log.Println("SafeShare server started at http://localhost:8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
