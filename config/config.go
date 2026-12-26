package config

import (
	"fmt"
	"os"
	"strings"
)

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	Username string
	Password string
}

type SiteConfig struct {
	siteName         string
	Folder           string
	StoreFolder      string
	PHP              string
	SessionName      string
	Database         DatabaseConfig
	DatabaseOriginal DatabaseConfig
}

func Load(siteName string, sessionName string) (*SiteConfig, error) {
	prefix := "SITE_" + strings.ToUpper(siteName)

	cfg := &SiteConfig{
		siteName:    siteName,
		SessionName: sessionName,
		Folder:      os.Getenv(prefix + "_FOLDER"),
		StoreFolder: os.Getenv(prefix + "_STORE_FOLDER"),
		PHP:         os.Getenv(prefix + "_PHP"),

		Database: DatabaseConfig{
			Host:     os.Getenv(prefix + "_DB_HOST"),
			Port:     os.Getenv(prefix + "_DB_PORT"),
			Name:     os.Getenv(prefix + "_DB_DATABASE"),
			Username: os.Getenv(prefix + "_DB_USERNAME"),
			Password: os.Getenv(prefix + "_DB_PASSWORD"),
		},

		DatabaseOriginal: DatabaseConfig{
			Host:     os.Getenv(prefix + "_ORIGINAL_DB_HOST"),
			Port:     os.Getenv(prefix + "_ORIGINAL_DB_PORT"),
			Name:     os.Getenv(prefix + "_ORIGINAL_DB_DATABASE"),
			Username: os.Getenv(prefix + "_ORIGINAL_DB_USERNAME"),
			Password: os.Getenv(prefix + "_ORIGINAL_DB_PASSWORD"),
		},
	}

	if cfg.Folder == "" {
		return nil, fmt.Errorf("site config not found: %s", siteName)
	}

	return cfg, nil
}
