package config

import (
	"fmt"
	"os"
	"go.yaml.in/yaml/v4"
	"time"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	Redis RedisConfig `yaml:"redis"`
	Kafka KafkaConfig `yaml:"kafka"`
	JWT JWTConfig `yaml:"-"`
}

// из env пароль и юзернэйм 
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int	`yaml:"port"`
	Username string `yaml:"-"`
	Password string `yaml:"-"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}
// из env
type JWTConfig struct {
    Secret string
}

type RedisConfig struct {
    Host string `yaml:"host"`
    Port int `yaml:"port"`
    TTL time.Duration `yaml:"ttl"`
}

type KafkaConfig struct {
    Host string `yaml:"host"`
    Port int `yaml:"port"`
    AdoptionTopicName string `yaml:"adoption_topic_name"`
    AnimalTopicName string `yaml:"animal_topic_name"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать файл конфигурации: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("не удалось разобрать файл yaml: %w", err)
	}

	config.Database.Username = os.Getenv("ADOPTION_DB_USER")
	config.Database.Password = os.Getenv("ADOPTION_DB_PASSWORD")
	if config.Database.Username == "" || config.Database.Password == "" {
		return nil, fmt.Errorf("не задано имя пользователя или пароль бд")
	}

    config.JWT.Secret = os.Getenv("JWT_SECRET")
    if config.JWT.Secret == "" {
        return nil, fmt.Errorf("не задан секретный ключ")
    }
	return &config, nil
}