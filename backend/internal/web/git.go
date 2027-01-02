package web

import (
	"compress/gzip"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ingot-git/monolith/backend/internal/database"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func getRepo(c *gin.Context, logger *zap.Logger, db *gorm.DB) (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		c.Status(500)
		return "", false
	}
	user := c.Param("user")
	repo := c.Param("repo")
	repo = strings.TrimSuffix(repo, ".git")
	var found database.Repo
	// if its in the database assume it is in the fs
	tmp := db.WithContext(c.Request.Context()).Joins("Owner").Where(`lower("Owner".username) = lower(?) AND lower(repos.name) = lower(?)`, user, repo).Take(&found)
	if errors.Is(tmp.Error, gorm.ErrRecordNotFound) {
		c.Status(404)
		return "", false
	} else if tmp.Error != nil {
		c.Status(500)
		logger.Error("error in querying database", zap.String("user", user), zap.String("repo", repo), zap.Error(tmp.Error))
		return "", false
	}
	return filepath.Join(home, "ingot-repos", found.ID.String()), true
}

func Git(g *gin.RouterGroup, logger *zap.Logger, db *gorm.DB) {
	g.GET("/info/refs", func(c *gin.Context) {
		svc := c.Query("service")
		svcUp := svc == "git-upload-pack"
		if svc != "git-upload-pack" && svc != "git-receive-pack" {
			c.Status(400)
			return
		}
		path, ok := getRepo(c, logger, db)
		if !ok {
			return
		}
		var res []byte
		var err error
		if svcUp {
			res, err = exec.Command("git", "upload-pack", "--stateless-rpc", "--advertise-refs", path).Output()
		} else {
			res, err = exec.Command("git", "receive-pack", "--stateless-rpc", "--advertise-refs", path).Output()
		}
		if err != nil {
			c.Status(500)
			return
		}
		var data []byte
		if svcUp {
			data = []byte("001e# service=git-upload-pack\n0000")
		} else {
			data = []byte("001f# service=git-receive-pack\n0000")
		}
		data = append(data, res...)
		if svcUp {
			c.Data(200, "application/x-git-upload-pack-advertisement", data)
		} else {
			c.Data(200, "application/x-git-receive-pack-advertisement", data)
		}
	})

	g.POST("/git-upload-pack", func(c *gin.Context) {
		// only allow a content type of  application/x-git-upload-pack-request
		if c.ContentType() != "application/x-git-upload-pack-request" {
			c.Status(415)
			return
		}
		user := c.Param("user")
		repo := c.Param("repo")
		path, ok := getRepo(c, logger, db)
		if !ok {
			return
		}
		body := c.Request.Body
		if c.GetHeader("Content-Encoding") == "gzip" {
			gz, err := gzip.NewReader(body)
			if err != nil {
				logger.Warn("gzip reader failed", zap.Error(err), zap.String("repo", repo), zap.String("user", user))
				c.Status(500)
				return
			}
			defer gz.Close()
			body = gz
		}
		cmd := exec.Command("git", "upload-pack", "--stateless-rpc", path)
		// web request body -> git stdin
		// web request response <- git stdout
		cmd.Stdin = body
		cmd.Stdout = c.Writer
		err := cmd.Run()
		if err != nil {
			c.Status(500)
			return
		}
	})

	g.POST("/git-receive-pack", func(c *gin.Context) {
		// only allow a content type of  application/x-git-receive-pack-request
		if c.ContentType() != "application/x-git-receive-pack-request" {
			c.Status(415)
			return
		}
		user := c.Param("user")
		repo := c.Param("repo")
		path, ok := getRepo(c, logger, db)
		if !ok {
			return
		}
		body := c.Request.Body
		if c.GetHeader("Content-Encoding") == "gzip" {
			gz, err := gzip.NewReader(body)
			if err != nil {
				logger.Warn("gzip reader failed", zap.Error(err), zap.String("repo", repo), zap.String("user", user))
				c.Status(500)
				return
			}
			defer gz.Close()
			body = gz
		}
		cmd := exec.Command("git", "receive-pack", "--stateless-rpc", path)
		// web request body -> git stdin
		// web request response <- git stdout
		cmd.Stdin = body
		cmd.Stdout = c.Writer
		err := cmd.Run()
		if err != nil {
			c.Status(500)
			return
		}
	})
}
