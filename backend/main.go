package main

import (
	"compress/gzip"
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/ingot-git/monolith/backend/internal/util"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func getRepo(c *gin.Context) (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		c.Status(500)
		return "", false
	}
	user := c.Param("user")
	repo := c.Param("repo")
	pathArgs := []string{home, "ingot-repos"}
	path := filepath.Join(pathArgs...)
	// [1] checks if directory exists, and if directory is a directory
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		c.Status(500)
		return "", false
	} else if err != nil {
		c.Status(500)
		return "", false
	} else if !info.IsDir() {
		c.Status(500)
		return "", false
	}
	// same as [1] but for the user directory
	pathArgs = append(pathArgs, user)
	path = filepath.Join(pathArgs...)
	if errors.Is(err, os.ErrNotExist) {
		c.Status(404)
		return "", false
	} else if err != nil {
		c.Status(500)
		return "", false
	} else if !info.IsDir() {
		c.Status(500)
		return "", false
	}
	//same as [1] but for the repo directory
	pathArgs = append(pathArgs, repo)
	path = filepath.Join(pathArgs...)
	if errors.Is(err, os.ErrNotExist) {
		c.Status(404)
		return "", false
	} else if err != nil {
		c.Status(500)
		return "", false
	} else if !info.IsDir() {
		c.Status(500)
		return "", false
	}
	return path, true
}

func main() {
	cfg := zap.NewDevelopmentConfig()
	cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	logger, err := cfg.Build()
	if err != nil {
		os.Exit(1)
	}
	r := gin.New()

	r.Use(util.Logger(logger), util.Recovery(logger))

	g := r.Group("/:user/:repo")

	g.GET("/info/refs", func(c *gin.Context) {
		svc := c.Query("service")
		svcUp := svc == "git-upload-pack"
		if svc != "git-upload-pack" && svc != "git-receive-pack" {
			c.Status(400)
			return
		}
		path, ok := getRepo(c)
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
		path, ok := getRepo(c)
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
		path, ok := getRepo(c)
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

	//r.GET("/:user/:repo", func(c *gin.Context) {
	//	user := c.Param("user")
	//	repo := c.Param("repo")
	//	logger.Warn(user)
	//	logger.Warn(repo)
	//	c.Status(418)
	//})

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed", zap.Error(err))
	}
}
