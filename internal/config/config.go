package config

import (
	"gopkg.in/yaml.v3"
	"os"
)

// Config es la estructura que mapea el archivo config.yml
type Config struct {
	Server struct {
		Port string `yaml:"port"`
	} `yaml:"server"`
}

// Load carga la configuración desde el archivo config.yml
func Load() (*Config, error) {
	f, err := os.Open("configs/config.yml")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	decoder := yaml.NewDecoder(f)
	err = decoder.Decode(&cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
