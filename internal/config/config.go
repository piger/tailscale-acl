package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	APIKey            string `yaml:"api_key"`
	Tailnet           string `yaml:"tailnet"`
	OAuthClientID     string `yaml:"oauth_client_id"`
	OAuthClientSecret string `yaml:"oauth_client_secret"`
}

func New() *Config {
	return &Config{
		APIKey:            os.Getenv("TAILSCALE_API_KEY"),
		Tailnet:           os.Getenv("TAILSCALE_TAILNET"),
		OAuthClientID:     os.Getenv("TAILSCALE_OAUTH_CLIENT_ID"),
		OAuthClientSecret: os.Getenv("TAILSCALE_OAUTH_CLIENT_SECRET"),
	}
}

func NewFromFile(filename string) (*Config, error) {
	fh, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer fh.Close()

	var config Config
	if err := yaml.NewDecoder(fh).Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
