// Package config encapsulates reading in a config file and deserializing into a collection of monitoring targets
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the entire configuration file, containing multiple targets
type Config struct {
	Targets []HealthTarget `yaml:"targets"`
}

// HealthTarget is a struct representing one service/site to monitor
type HealthTarget struct {
	Name    string `yaml:"name"`
	URL     string `yaml:"url"`
	Timeout int    `yaml:"timeout"`
	APIKey  string `yaml:"apiKey"`
}

func ParseConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("could not read file %s: %w", path, err)
	}
	// fmt.Println(string(data))
	var result Config
	err = yaml.Unmarshal(data, &result)
	if err != nil {
		return Config{}, fmt.Errorf("error unmarshalling the file:%w", err)
	}
	return result, nil
}
