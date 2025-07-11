package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type KafkaConfig struct {
	Host          string `yaml:"host"`
	Port          string `yaml:"port"`
	OrderTopic    string `yaml:"order_topic"`
	ConsumerGroup string `yaml:"consumer_group_id"`
	Brokers       string `yaml:"brokers"`
}

type Config struct {
	Kafka KafkaConfig `yaml:"kafka"`
}

func LoadConfig(filename string) (*Config, error) {
	if filename == "" {
		filename = "config.yaml"
	}

	cleanPath := filepath.Clean(filename)
	f, err := os.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()

	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}

	return &cfg, nil
}
