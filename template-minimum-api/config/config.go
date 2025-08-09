package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig `yaml:"server"`
}

type ServerConfig struct {
	Address        string `yaml:"address"`
	Logfile        string `yaml:"logfile"`
	Mode           string `yaml:"mode"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

// MustLoadConfig loads the config file and panics on failure
func MustLoadConfig(path string) *Config {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	cfg := new(Config)
	if err := yaml.Unmarshal(b, cfg); err != nil {
		panic(err)
	}

	return cfg
}
