package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/ingot-git/monolith/backend/internal/config"
	"github.com/ingot-git/monolith/backend/internal/server"
	"github.com/ingot-git/monolith/backend/internal/storage"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	cfgPath := flag.String("config", "cfg.yml", "path to config file")
	flag.Parse()

	logCfg := zap.NewDevelopmentConfig()
	logCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	logger, err := logCfg.Build()
	if err != nil {
		log.Fatalf("build logger: %v", err)
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		logger.Fatal("load config", zap.Error(err))
	}
	if _, err := os.Stat(cfg.Repos.Root); err != nil {
		logger.Fatal("repo root", zap.Error(err))
	}
	blobs, err := storage.NewBlobs(context.Background(), cfg.Blobs)
	if err != nil {
		logger.Fatal("open blob storage", zap.Error(err))
	}

	r := server.New(storage.Repos{Root: cfg.Repos.Root}, blobs, logger)
	if err := r.Run(cfg.Addr); err != nil {
		logger.Fatal("server failed", zap.Error(err))
	}
}
