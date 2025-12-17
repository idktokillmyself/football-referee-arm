package config

import (
	"os"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	Port       string
}

func Load() *Config {
	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "referee_user"),
		DBPassword: getEnv("DB_PASSWORD", "secure_password_123"),
		DBName:     getEnv("DB_NAME", "referee_db"),
		JWTSecret:  getEnv("JWT_SECRET", "your_super_secret_jwt_key_change_this_in_production"),
		Port:       getEnv("PORT", "8081"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
