package util

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Logger a basic gin -> zap logger
func Logger(log *zap.Logger) gin.HandlerFunc {
	log = log.WithOptions(zap.WithCaller(false)).Named("http")
	return func(c *gin.Context) {
		start := time.Now()
		c.Next() // runs rest of whatever
		elapsed := time.Since(start)
		status := c.Writer.Status()
		fields := []zap.Field{}
		fields = append(fields, zap.Duration("took", elapsed))
		fields = append(fields, zap.Int("status", status))
		fields = append(fields, zap.String("method", c.Request.Method))
		fields = append(fields, zap.String("ip", c.ClientIP()))
		fields = append(fields, zap.String("path", c.Request.URL.Path))
		if len(c.Errors) > 0 {
			fields = append(fields, zap.Strings("errs", c.Errors.Errors()))
		}
		if status >= 200 && status < 300 {
			log.Info("request", fields...)
		} else if status >= 300 && status < 400 {
			log.Warn("request", fields...)
		} else if status >= 400 && status < 600 {
			log.Error("request", fields...)
		} else {
			log.Debug("request", fields...)
		}
	}
}

// Recovery zap recovery
func Recovery(log *zap.Logger) gin.HandlerFunc {
	log = log.WithOptions(zap.WithCaller(false)).Named("http")
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic recovered",
					zap.Any("panic", r),
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.Stack("stack"),
				)
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()

		c.Next()
	}
}
