package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

func Load[T any](applicationName string) T {
	v := viper.New()
	v.SetConfigType("json")
	v.SetConfigName("config")
	v.AddConfigPath(getConfigPath(applicationName))

	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var config T
	if err := v.Unmarshal(&config); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	return config
}

func getConfigPath(applicationName string) string {
	wd, err := os.Getwd()

	if err != nil {
		log.Fatalf("Failed to get working directory: %v", err)
	}

	return filepath.Join(wd, "config", applicationName)
}
