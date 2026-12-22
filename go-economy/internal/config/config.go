package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	ServerPort string
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
}

const (
	SERVER_PORT = "8080"
	DB_HOST     = "localhost"
	DB_PORT     = "5432"
	DB_USER     = "postgres"
	DB_PASSWORD = ""
	DB_NAME     = "economy"
	DB_SSL_MODE = "disable"
)

func Load() (*Config, error) {
	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = SERVER_PORT
	}
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = DB_HOST
	}
	dbPortStr := os.Getenv("DB_PORT")
	if dbPortStr == "" {
		dbPortStr = DB_PORT
	}
	dbPort, err := strconv.Atoi(dbPortStr)
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}
	if dbPort <= 0 || dbPort > 65535 {
		return nil, fmt.Errorf("invalid DB_PORT: must be between 1 and 65535")
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = DB_USER
	}
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = DB_NAME
	}
	dbSSLMode := os.Getenv("DB_SSL_MODE")
	if dbSSLMode == "" {
		dbSSLMode = DB_SSL_MODE
	}

	cfg := &Config{
		ServerPort: serverPort,
		DBHost:     dbHost,
		DBPort:     dbPort,
		DBUser:     dbUser,
		DBPassword: dbPassword,
		DBName:     dbName,
		DBSSLMode:  dbSSLMode,
	}
	return cfg, nil
}
