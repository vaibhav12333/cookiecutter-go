package config

import (
	"log"

	"github.com/spf13/viper"
)

type AppConfig struct {
	App struct {
		Name string
		Port string
		Env  string
	}
	DB struct {
		Host     string
		Port     int
		User     string
		Password string
		Name     string
	}
}

var C AppConfig

func LoadConfig() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")

	if err := viper.ReadInConfig(); err != nil {
		log.Println("❗ No config.yaml found, using env vars")
	}

	err := viper.Unmarshal(&C)
	if err != nil {
		return err
	}

	return nil
}
