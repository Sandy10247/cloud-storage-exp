// Package config loads process settings from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Version is overridden at build time:
//
//	-X cloud-storage-exp/internal/config.Version=v1.2.3
var Version = "dev"

// Config is the runtime configuration for the file server.
type Config struct {
	Addr       string
	StorageDir string
	Version    string
	MaxUpload  int64
}

// Load reads configuration from the environment.
// ADDR, STORAGE_DIR, and MAX_UPLOAD_BYTES are required.
func Load() (Config, error) {

	// read environment variables; empty values are errors

	addr := os.Getenv("ADDR")
	if addr == "" {
		return Config{}, fmt.Errorf("ADDR is not set")
	}
	storageDir := os.Getenv("STORAGE_DIR")
	if storageDir == "" {
		return Config{}, fmt.Errorf("STORAGE_DIR is not set")
	}
	maxUpload := os.Getenv("MAX_UPLOAD_BYTES")
	if maxUpload == "" {
		return Config{}, fmt.Errorf("MAX_UPLOAD_BYTES is not set")
	}
	maxUploadInt, err := strconv.ParseInt(maxUpload, 10, 64)
	if err != nil {
		return Config{}, fmt.Errorf("MAX_UPLOAD_BYTES is not a valid integer: %w", err)
	}
	return Config{
		Addr:       addr,
		StorageDir: storageDir,
		Version:    Version,
		MaxUpload:  maxUploadInt,
	}, nil
}
