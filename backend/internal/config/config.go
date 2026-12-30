package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
)

type Config struct {
	Addr  string `yaml:"addr"`
	Repos Repos  `yaml:"repos"`
	Blobs Blobs  `yaml:"blobs"`
}

type Repos struct {
	Root string `yaml:"root"`
}

type Blobs struct {
	Driver   string `yaml:"driver"`
	Path     string `yaml:"path"`
	Bucket   string `yaml:"bucket"`
	Region   string `yaml:"region"`
	Endpoint string `yaml:"endpoint"`
}

func Load(path string) (Config, error) {
	cfg := Config{Addr: ":8080"}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if err := yaml.NewDecoder(bytes.NewReader(data), yaml.Strict()).Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return cfg, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

func (c Config) validate() error {
	if c.Repos.Root == "" {
		return errors.New("repos.root is required")
	}
	switch c.Blobs.Driver {
	case "local":
		if c.Blobs.Path == "" {
			return errors.New("blobs.path is required for the local driver")
		}
	case "s3":
		if c.Blobs.Bucket == "" {
			return errors.New("blobs.bucket is required for the s3 driver")
		}
	default:
		return fmt.Errorf("unknown blobs.driver %q, want local or s3", c.Blobs.Driver)
	}
	return nil
}
