package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Port          string `mapstructure:"PORT"`
	DBUsername    string `mapstructure:"DB_USERNAME"`
	DBPassword    string `mapstructure:"DB_PASSWORD"`
	DBUrl         string `mapstructure:"DB_URL"`
	RedisUrl      string `mapstructure:"REDIS_URL"`
	DBDatabase    string `mapstructure:"DB_DATABASE"`
	DBPort        string `mapstructure:"DB_PORT"`
	MinioHost     string `mapstructure:"MINIO_HOST"`
	MinioPort     string `mapstructure:"MINIO_PORT"`
	MinioUser     string `mapstructure:"MINIO_USER"`
	MinioPassword string `mapstructure:"MINIO_PASSWORD"`
	MinioBucket   string `mapstructure:"MINIO_BUCKET"`
	GRPCPort      string `mapstructure:"GRPCPORT"`
	RabbitMQHost  string `mapstructure:"RABBITMQ_HOST"`
	RabbitMQPort  string `mapstructure:"RABBITMQ_PORT"`
	RabbitMQUser  string `mapstructure:"RABBITMQ_USER"`
	RabbitMQPass  string `mapstructure:"RABBITMQ_PASS"`
}

var ENV Config

func LoadConfig() {
	viper.AutomaticEnv()

	viper.BindEnv("PORT")
	viper.BindEnv("DB_USERNAME")
	viper.BindEnv("DB_PASSWORD")
	viper.BindEnv("DB_URL")
	viper.BindEnv("REDIS_URL")
	viper.BindEnv("DB_DATABASE")
	viper.BindEnv("DB_PORT")
	viper.BindEnv("MINIO_HOST")
	viper.BindEnv("MINIO_PORT")
	viper.BindEnv("MINIO_USER")
	viper.BindEnv("MINIO_PASSWORD")
	viper.BindEnv("MINIO_BUCKET")
	viper.BindEnv("GRPCPORT")

	viper.BindEnv("RABBITMQ_HOST")
	viper.BindEnv("RABBITMQ_PORT")
	viper.BindEnv("RABBITMQ_USER")
	viper.BindEnv("RABBITMQ_PASS")

	// viper.SetConfigFile(".env")
	// viper.ReadInConfig()
	// viper.AutomaticEnv()

	if err := viper.Unmarshal(&ENV); err != nil {
		log.Fatal("Cannot unmarshal config:", err)
	}
}
