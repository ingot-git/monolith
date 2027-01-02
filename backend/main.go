package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ingot-git/monolith/backend/internal/util"
	"github.com/ingot-git/monolith/backend/internal/web"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.yaml.in/yaml/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// logger
	cfg := zap.NewDevelopmentConfig()
	cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	fileFlag := flag.String("file", "cfg.yml", "config file")
	flag.Parse()
	logger, err := cfg.Build()
	if err != nil {
		os.Exit(1)
	}
	file, err := os.ReadFile(*fileFlag)
	// cfg stuff
	if err != nil {
		logger.Fatal("unable to open cfg")
	}
	var config util.Config
	err = yaml.Load(file, &config)
	if err != nil {
		logger.Fatal("error in parsing cfg", zap.Error(err))
	}
	// postgres stuff
	logger.Debug("connecting to postgres", zap.String("host", config.Database.Host))
	connString := fmt.Sprintf("postgres://%s:%s@%s/%s", config.Database.Username, config.Database.Password, config.Database.Host, config.Database.Database)
	pool, err := pgxpool.New2(context.Background(), connString, pgxpool.Options{})
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	timeout, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	err = pool.Ping(timeout)
	if err != nil {
		logger.Fatal("failed to ping database", zap.Error(err))
	}
	cancel()
	defer pool.Close()
	conn := stdlib.OpenDBFromPool(pool)
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: conn,
	}))
	if err != nil {
		logger.Fatal("failed to create gorm", zap.Error(err))
	}
	// and finally gin
	r := gin.New()
	r.Use(util.Logger(logger), util.Recovery(logger))

	g := r.Group("/:user/:repo")

	web.Git(g, logger, db)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server failed", zap.Error(err))
	}
}
