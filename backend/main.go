package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/ingot-git/monolith/backend/internal/util"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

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
		user := c.Param("user")
		repo := c.Param("repo")
		svc := c.Query("service")
		if svc != "git-upload-pack" {
			c.Status(400)
			return
		}
		folder := filepath.Join("/home/jerren/ingot-repos", user, repo)
		res, err := exec.Command("git", "upload-pack", "--stateless-rpc", "--advertise-refs", folder).Output()
		if err != nil {
			c.Status(500)
			return
		}
		var data []byte = []byte("001e# service=git-upload-pack\n0000")
		data = append(data, res...)
		c.Data(200, "application/x-git-upload-pack-advertisement", data)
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
