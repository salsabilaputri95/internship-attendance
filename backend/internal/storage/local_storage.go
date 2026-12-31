package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type LocalStorageService struct {
	basePath string
	baseURL  string
}

func NewLocalStorageService(basePath string, baseURL string) (*LocalStorageService, error) {
	// Ensure directory exists
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	return &LocalStorageService{
		basePath: basePath,
		baseURL:  strings.TrimRight(baseURL, "/"),
	}, nil
}

func (s *LocalStorageService) UploadFile(ctx context.Context, originalName string, contentType string, fileReader io.Reader, size int64) (string, error) {
	// 1. Max size validation (2 MB)
	const maxFileSize = 2 * 1024 * 1024
	if size > maxFileSize {
		return "", errors.New("ukuran file melebihi batas maksimum 2MB")
	}

	// 2. Read first 512 bytes and sniff actual content type (never trust client header/extension alone)
	limitedReader := io.LimitReader(fileReader, maxFileSize+1)
	headerBuf := make([]byte, 512)
	n, err := io.ReadFull(limitedReader, headerBuf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", fmt.Errorf("gagal membaca konten file: %w", err)
	}
	headerBuf = headerBuf[:n]
	if n == 0 {
		return "", errors.New("file foto kosong")
	}

	detectedType := http.DetectContentType(headerBuf)
	allowedTypes := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}

	ext, allowed := allowedTypes[detectedType]
	if !allowed {
		return "", errors.New("format konten file tidak valid, gunakan gambar JPG, PNG, atau WebP asli")
	}

	// 3. Generate secure random filename
	fileName := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	targetFilePath := filepath.Join(s.basePath, fileName)

	// 4. Create and write file with strict max size enforcement
	dst, err := os.Create(targetFilePath)
	if err != nil {
		return "", fmt.Errorf("gagal membuat file tujuan: %w", err)
	}

	combined := io.MultiReader(bytes.NewReader(headerBuf), limitedReader)
	written, copyErr := io.Copy(dst, combined)
	closeErr := dst.Close()

	if copyErr != nil {
		_ = os.Remove(targetFilePath)
		return "", fmt.Errorf("gagal menulis file ke storage: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(targetFilePath)
		return "", fmt.Errorf("gagal menyimpan file ke storage: %w", closeErr)
	}
	if written > maxFileSize {
		_ = os.Remove(targetFilePath)
		return "", errors.New("ukuran file melebihi batas maksimum 2MB")
	}

	// 5. Return accessible URL path
	fileURL := fmt.Sprintf("%s/uploads/%s", s.baseURL, fileName)
	return fileURL, nil
}

func (s *LocalStorageService) DeleteFile(ctx context.Context, fileName string) error {
	filePath := filepath.Join(s.basePath, filepath.Base(fileName))
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *LocalStorageService) GetFileURL(fileName string) string {
	return fmt.Sprintf("%s/uploads/%s", s.baseURL, filepath.Base(fileName))
}
