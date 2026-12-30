package storage

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/ingot-git/monolith/backend/internal/config"
)

var (
	ErrBlobNotFound = errors.New("blob not found")
	ErrSizeMismatch = errors.New("blob size mismatch")
)

func NewBlobs(ctx context.Context, cfg config.Blobs) (Blobs, error) {
	switch cfg.Driver {
	case "local":
		return NewLocalBlobs(cfg.Path)
	case "s3":
		return NewS3Blobs(ctx, cfg)
	default:
		return nil, fmt.Errorf("unknown blob driver %q", cfg.Driver)
	}
}

type sizedReader struct {
	r    io.Reader
	left int64
}

func (s *sizedReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	s.left -= int64(n)
	if s.left < 0 || (err == io.EOF && s.left != 0) {
		return n, ErrSizeMismatch
	}
	return n, err
}
