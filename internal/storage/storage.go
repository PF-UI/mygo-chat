package storage

import (
	"context"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

type Service interface {
	Save(ctx context.Context, file *multipart.FileHeader) (string, error)
}

type LocalService struct {
	base string
}

func NewLocal(base string) (*LocalService, error) {
	if err := os.MkdirAll(base, 0o755); err != nil {
		return nil, err
	}
	return &LocalService{base: base}, nil
}

func (s *LocalService) Save(ctx context.Context, file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	name := fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename)
	path := filepath.Join(s.base, name)
	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := dst.ReadFrom(src); err != nil {
		return "", err
	}

	// 返回可被前端访问的 URL 路径（静态目录挂载在 /files）
	return fmt.Sprintf("/files/%s", name), nil
}

