package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxFileSize = 10 * 1024 * 1024

var allowedExtensions = map[string]bool{
	".txt":  true,
	".pdf":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
}

var allowedContentTypes = []string{
	"text/plain",
	"application/pdf",
	"image/png",
	"image/jpeg",
}

type uploadRequest struct {
	Type    string `json:"type"`
	Payload struct {
		Pathname      string  `json:"pathname"`
		ClientPayload *string `json:"clientPayload"`
		Multipart     bool    `json:"multipart"`
	} `json:"payload"`
}

type tokenPayload struct {
	AllowedContentTypes []string `json:"allowedContentTypes"`
	MaximumSizeInBytes  int      `json:"maximumSizeInBytes"`
	AddRandomSuffix     bool     `json:"addRandomSuffix"`
	Pathname            string   `json:"pathname"`
	ValidUntil          int64    `json:"validUntil"`
}

type uploadResponse struct {
	Type        string `json:"type"`
	ClientToken string `json:"clientToken"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func constantTimeEqual(a, b string) bool {
	return len(a) == len(b) && hmac.Equal([]byte(a), []byte(b))
}

func createClientToken(pathname, readWriteToken string) (string, error) {
	parts := strings.Split(readWriteToken, "_")
	if len(parts) < 4 || parts[3] == "" {
		return "", http.ErrNoCookie
	}

	payload := tokenPayload{
		AllowedContentTypes: allowedContentTypes,
		MaximumSizeInBytes:  maxFileSize,
		AddRandomSuffix:     true,
		Pathname:            pathname,
		ValidUntil:          time.Now().Add(time.Hour).UnixMilli(),
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	encodedPayload := base64.StdEncoding.EncodeToString(payloadJSON)

	mac := hmac.New(sha256.New, []byte(readWriteToken))
	_, _ = mac.Write([]byte(encodedPayload))
	signature := hex.EncodeToString(mac.Sum(nil))

	tokenData := signature + "." + encodedPayload
	encodedTokenData := base64.StdEncoding.EncodeToString([]byte(tokenData))

	return "vercel_blob_client_" + parts[3] + "_" + encodedTokenData, nil
}

func BlobUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	uploadKey := os.Getenv("SAFESHARE_UPLOAD_KEY")
	if uploadKey == "" {
		fail(w, http.StatusInternalServerError, "Upload authentication is not configured.")
		return
	}

	readWriteToken := os.Getenv("BLOB_READ_WRITE_TOKEN")
	if readWriteToken == "" {
		fail(w, http.StatusInternalServerError, "Blob storage is not configured.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Blob upload body read failed: %v", err)
		fail(w, http.StatusBadRequest, "Unable to read request body")
		return
	}

	log.Printf(
		"Blob upload request: content_length=%d, received_bytes=%d, content_type=%q",
		r.ContentLength,
		len(body),
		r.Header.Get("Content-Type"),
	)

	var req uploadRequest
	if err := json.Unmarshal(body, &req); err != nil {
		log.Printf("Blob upload JSON decode failed: %v", err)
		fail(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Type != "blob.generate-client-token" {
		fail(w, http.StatusBadRequest, "Invalid event type")
		return
	}

	if req.Payload.ClientPayload == nil ||
		!constantTimeEqual(*req.Payload.ClientPayload, uploadKey) {
		fail(w, http.StatusUnauthorized, "Invalid API Key")
		return
	}

	pathname := req.Payload.Pathname
	if pathname == "" ||
		pathname != filepath.Base(pathname) ||
		strings.ContainsAny(pathname, `/\`) {
		fail(w, http.StatusBadRequest, "Invalid filename")
		return
	}

	extension := strings.ToLower(filepath.Ext(pathname))
	if !allowedExtensions[extension] {
		fail(w, http.StatusBadRequest, "Unsupported file extension")
		return
	}

	clientToken, err := createClientToken(pathname, readWriteToken)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Unable to generate upload token")
		return
	}

	writeJSON(w, http.StatusOK, uploadResponse{
		Type:        req.Type,
		ClientToken: clientToken,
	})
}
