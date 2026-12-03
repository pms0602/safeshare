package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const MaxFileSize = 10 << 20

var allowedTypes = map[string]string{
	".txt":  "text/plain",
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
}

type UploadResult struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	ShareURL string `json:"share_url"`
}

func SaveFile(file io.Reader, originalName string) (*UploadResult, error) {
	ext := strings.ToLower(filepath.Ext(originalName))

	expectedMIME, ok := allowedTypes[ext]
	if !ok {
		return nil, errors.New("unsupported file extension")
	}

	data, err := io.ReadAll(io.LimitReader(file, MaxFileSize+1))
	if err != nil {
		return nil, err
	}

	if len(data) > MaxFileSize {
		return nil, errors.New("file size exceeds 10MB")
	}

	detectedMIME := http.DetectContentType(data)

	if !strings.HasPrefix(detectedMIME, expectedMIME) {
		return nil, errors.New("file content does not match extension")
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return nil, err
	}

	id := hex.EncodeToString(randomBytes)
	storageName := id + ext

	storageDir := filepath.Join("data", "uploads")

	if err := os.MkdirAll(storageDir, 0700); err != nil {
		return nil, err
	}

	storagePath := filepath.Join(storageDir, storageName)

	if err := os.WriteFile(storagePath, data, 0600); err != nil {
		return nil, err
	}

	return &UploadResult{
		ID:       id,
		Filename: filepath.Base(originalName),
		Size:     int64(len(data)),
		ShareURL: "/download/" + id,
	}, nil
}

func FindFile(id string) (string, error) {
	storageDir := filepath.Join("data", "uploads")

	for ext := range allowedTypes {
		filePath := filepath.Join(storageDir, id+ext)

		info, err := os.Stat(filePath)
		if err == nil && info.Mode().IsRegular() {
			return filePath, nil
		}
	}

	return "", errors.New("file not found")
}
