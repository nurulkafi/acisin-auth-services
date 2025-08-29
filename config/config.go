package config

import (
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    DBHost     string
    DBUser     string
    DBPassword string
    DBName     string
    DBPort     string
    DBSSLMode  string
    AppPort    string
    AppEnv     string
}

func LoadConfig() *Config {
    godotenv.Load()
    
    return &Config{
        DBHost:     os.Getenv("DB_HOST"),
        DBUser:     os.Getenv("DB_USER"),
        DBPassword: os.Getenv("DB_PASSWORD"),
        DBName:     os.Getenv("DB_NAME"),
        DBPort:     os.Getenv("DB_PORT"),
        DBSSLMode:  os.Getenv("DB_SSLMODE"),
        AppPort:    os.Getenv("APP_PORT"),
        AppEnv:     os.Getenv("APP_ENV"),
    }
}