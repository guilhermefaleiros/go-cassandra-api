package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name        string `mapstructure:"name"`
		Environment string `mapstructure:"environment"`
	} `mapstructure:"app"`

	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`

	Cassandra struct {
		Hosts    []string `mapstructure:"hosts"`
		Keyspace string   `mapstructure:"keyspace"`
	}
}

func LoadConfig(environment string) (*Config, error) {
	v := viper.New()

	v.SetConfigType("yaml")

	basePath, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current working directory: %w", err)
	}

	v.AddConfigPath(fmt.Sprintf("%s/config", basePath))
	v.SetConfigName(environment)

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.MergeInConfig(); err != nil {
		return nil, fmt.Errorf("error reading %s config: %w", environment, err)
	}

	for _, key := range v.AllKeys() {
		value := v.GetString(key)
		if strings.Contains(value, "${") {
			v.Set(key, os.ExpandEnv(value))
		}
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}
