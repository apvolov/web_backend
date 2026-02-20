package config

import (
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Config struct {
	ServiceHost string
	ServicePort int
	DB          struct {
		Host     string
		Port     int
		User     string
		Password string
		Name     string
	}

	Minio struct {
		Endpoint  string
		AccessKey string
		SecretKey string
		UseSSL    bool
		Bucket    string
	}

	Redis struct {
		Host string
		Port int
	}
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load()

	viper.SetConfigName("config")
	viper.SetConfigType("toml")
	viper.AddConfigPath("config")
	viper.AddConfigPath(".")

	viper.AutomaticEnv()

	viper.BindEnv("DB.Host", "DB_HOST")
	viper.BindEnv("DB.Port", "DB_PORT")
	viper.BindEnv("DB.User", "DB_USER")
	viper.BindEnv("DB.Password", "DB_PASS")
	viper.BindEnv("DB.Name", "DB_NAME")

	viper.BindEnv("Redis.Host", "REDIS_HOST")
	viper.BindEnv("Redis.Port", "REDIS_PORT")

	_ = viper.ReadInConfig()

	cfg := &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}

	log.Info("Config parsed successfully")
	return cfg, nil
}
