package storage

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"regexp"
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*$`)

var ErrBadName = errors.New("invalid user/repo name")

type Repos struct{ Root string }

func (r Repos) Path(user, repo string) (string, error) {
	if !nameRe.MatchString(user) || !nameRe.MatchString(repo) {
		return "", ErrBadName
	}
	return filepath.Join(r.Root, user, repo), nil
}

type Blobs interface {
	Put(ctx context.Context, key string, r io.Reader, size int64) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}
