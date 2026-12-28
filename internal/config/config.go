package config

import (
	"os"
	"strings"
)

const (
	EnvAPIURL   = "FLOMORPHIC_API_URL"
	EnvAPIToken = "FLOMORPHIC_API_TOKEN"
	DefaultURL  = "http://localhost:8025"
)

// Config is the FloMorphic API connection used by register/env/sync.
type Config struct {
	APIURL string
	Token  string
}

func Load(apiURL, token string) Config {
	cfg := Config{
		APIURL: firstNonEmpty(apiURL, os.Getenv(EnvAPIURL), DefaultURL),
		Token:  firstNonEmpty(token, os.Getenv(EnvAPIToken)),
	}
	cfg.APIURL = strings.TrimRight(strings.TrimSpace(cfg.APIURL), "/")
	return cfg
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
