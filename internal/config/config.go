package config

import "os"

// Config holds the configuration values for the application, such as server port, database URL, JWT secret, and Redis address. These values are typically loaded from environment variables to allow for flexible configuration across different environments (development, staging, production).
type Config struct {
	Port      string
	DBUrl     string
	JWTSecret string
	RedisAddr string
}

// Load reads the configuration values from environment variables and returns a Config struct populated with those values. This function is typically called at the start of the application to initialize the configuration settings.
func Load() *Config {
	return &Config{
		Port:      os.Getenv("PORT"),
		DBUrl:     os.Getenv("DB_URL"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		RedisAddr: os.Getenv("REDIS_ADDR"),
	}
}
