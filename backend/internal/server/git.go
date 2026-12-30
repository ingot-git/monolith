package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"

	"github.com/gin-gonic/gin"
	"github.com/ingot-git/monolith/backend/internal/storage"
)

func (s *Server) infoRefs(c *gin.Context) {
	if c.Query("service") != "git-upload-pack" {
		c.Status(http.StatusBadRequest)
		return
	}
	path, ok := s.repoPath(c)
	if !ok {
		return
	}

	var out, stderr bytes.Buffer
	cmd := uploadPackCmd(c.Request.Context(), c.GetHeader("Git-Protocol"), "--advertise-refs", path)
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		fail(c, http.StatusInternalServerError, gitError(err, &stderr))
		return
	}

	c.Header("Cache-Control", "no-cache")
	data := append([]byte("001e# service=git-upload-pack\n0000"), out.Bytes()...)
	c.Data(http.StatusOK, "application/x-git-upload-pack-advertisement", data)
}

func (s *Server) uploadPack(c *gin.Context) {
	if c.ContentType() != "application/x-git-upload-pack-request" {
		c.Status(http.StatusUnsupportedMediaType)
		return
	}
	path, ok := s.repoPath(c)
	if !ok {
		return
	}

	body := c.Request.Body
	if c.GetHeader("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(body)
		if err != nil {
			fail(c, http.StatusBadRequest, err)
			return
		}
		defer gz.Close()
		body = gz
	}

	c.Header("Content-Type", "application/x-git-upload-pack-result")
	c.Header("Cache-Control", "no-cache")

	var stderr bytes.Buffer
	cmd := uploadPackCmd(c.Request.Context(), c.GetHeader("Git-Protocol"), path)
	cmd.Stdin = body
	cmd.Stdout = c.Writer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		fail(c, http.StatusInternalServerError, gitError(err, &stderr))
	}
}

func (s *Server) repoPath(c *gin.Context) (string, bool) {
	path, err := s.repos.Path(c.Param("user"), c.Param("repo"))
	if err == nil {
		_, err = os.Stat(path)
	}
	switch {
	case err == nil:
		return path, true
	case errors.Is(err, storage.ErrBadName):
		fail(c, http.StatusBadRequest, err)
	case errors.Is(err, fs.ErrNotExist):
		fail(c, http.StatusNotFound, err)
	default:
		fail(c, http.StatusInternalServerError, err)
	}
	return "", false
}

func uploadPackCmd(ctx context.Context, protocol string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"upload-pack", "--stateless-rpc"}, args...)...)
	if protocol != "" {
		cmd.Env = append(os.Environ(), "GIT_PROTOCOL="+protocol)
	}
	return cmd
}

func gitError(err error, stderr *bytes.Buffer) error {
	return fmt.Errorf("git upload-pack: %w: %s", err, bytes.TrimSpace(stderr.Bytes()))
}

func fail(c *gin.Context, status int, err error) {
	_ = c.Error(err)
	if !c.Writer.Written() {
		c.Status(status)
	}
}
