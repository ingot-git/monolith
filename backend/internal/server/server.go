package server

import (
	"github.com/gin-gonic/gin"
	"github.com/ingot-git/monolith/backend/internal/storage"
	"github.com/ingot-git/monolith/backend/internal/util"
	"go.uber.org/zap"
)

type Server struct {
	repos storage.Repos
	blobs storage.Blobs
}

func New(repos storage.Repos, blobs storage.Blobs, log *zap.Logger) *gin.Engine {
	s := &Server{repos: repos, blobs: blobs}

	r := gin.New()
	r.Use(util.Logger(log), util.Recovery(log))

	g := r.Group("/:user/:repo")
	g.GET("/info/refs", s.infoRefs)
	g.POST("/git-upload-pack", s.uploadPack)

	return r
}
