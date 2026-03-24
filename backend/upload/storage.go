package upload

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const maxUploadSize = 5 * 1024 * 1024 // 5MB

type Storage struct {
	uploadDir string
	baseURL   string
}

func NewStorage(uploadDir, baseURL string) (*Storage, error) {
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, err
	}
	return &Storage{uploadDir: uploadDir, baseURL: baseURL}, nil
}

var allowedExt = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".svg":  true,
}

func (s *Storage) SaveFile(file *multipart.FileHeader) (string, error) {
	if file.Size > maxUploadSize {
		return "", fmt.Errorf("file too large: max 5MB")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext == "" {
		ext = ".jpg"
	}
	if !allowedExt[ext] {
		return "", fmt.Errorf("unsupported file extension: %s", ext)
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	filename := uuid.New().String() + ext
	dstPath := filepath.Join(s.uploadDir, filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	return s.baseURL + "/uploads/" + filename, nil
}

func (s *Storage) SaveBase64(dataURL string) (string, error) {
	if !strings.HasPrefix(dataURL, "data:image/") {
		return "", fmt.Errorf("invalid base64 data URL")
	}

	parts := strings.SplitN(dataURL, ";base64,", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid base64 data URL format")
	}

	head := strings.TrimPrefix(parts[0], "data:image/")
	ext := mimeToExt(head)
	if !allowedExt[ext] {
		return "", fmt.Errorf("unsupported image type: %s", head)
	}

	decoded, err := decodeBase64(parts[1])
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}
	if len(decoded) > maxUploadSize {
		return "", fmt.Errorf("file too large: max 5MB")
	}

	filename := uuid.New().String() + ext
	dstPath := filepath.Join(s.uploadDir, filename)
	if err := os.WriteFile(dstPath, decoded, 0644); err != nil {
		return "", err
	}

	return s.baseURL + "/uploads/" + filename, nil
}

func mimeToExt(mimeType string) string {
	switch mimeType {
	case "jpeg", "jpg":
		return ".jpg"
	case "png":
		return ".png"
	case "gif":
		return ".gif"
	case "webp":
		return ".webp"
	case "svg+xml", "svg":
		return ".svg"
	default:
		return ""
	}
}

func (s *Storage) DeleteFiles(urls []string) {
	for _, url := range urls {
		if url == "" {
			continue
		}
		// Extract filename from URL like "/uploads/xxx.jpg" or "http://host/uploads/xxx.jpg"
		const prefix = "/uploads/"
		idx := strings.LastIndex(url, prefix)
		if idx == -1 {
			continue
		}
		filename := url[idx+len(prefix):]
		if filename == "" || strings.Contains(filename, "/") || strings.Contains(filename, "..") {
			continue
		}
		path := filepath.Join(s.uploadDir, filename)
		_ = os.Remove(path)
	}
}

func decodeBase64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}

