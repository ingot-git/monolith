package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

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
	// example paths
	r.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.GET("/path/:name", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.GET("/slow", func(c *gin.Context) {
		time.Sleep(2 * time.Second)
		c.Status(http.StatusOK)
	})

	r.GET("/error", func(c *gin.Context) {
		c.Error(errors.New("error"))
		c.Status(http.StatusInternalServerError)
	})

	r.GET("/panic", func(c *gin.Context) {
		panic("panic")
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed", zap.Error(err))
	}
}
