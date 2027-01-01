package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/ingot-git/monolith/backend/internal/util"
	"github.com/ingot-git/monolith/backend/internal/web"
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

	web.Git(g, logger)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed", zap.Error(err))
	}
}
