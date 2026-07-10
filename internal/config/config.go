package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server             ServerConfig       `yaml:"server" json:"server"`
	LoadBalancerConfig LoadBalancerConfig `yaml:"loadBalancer" json:"loadBalancer"`
	Urls               []string           `yaml:"urls" json:"urls"`
}

type ServerConfig struct {
	Port string `yaml:"port" json:"port"`
}

type LoadBalancerConfig struct {
	Strategy      string `yaml:"strategy" json:"strategy"`
	EnableLogging bool   `yaml:"enableLogging" json:"enableLogging"`
	EnableMetrics bool   `yaml:"enableMetrics" json:"enableMetrics"`
}

func LoadConfig(filePath string, config *Config) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	err = yaml.Unmarshal(data, config)
	if err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return nil
}
func (c *Config) GetServerPort() string {
	return c.Server.Port
}
