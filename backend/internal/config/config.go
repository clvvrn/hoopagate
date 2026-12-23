package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL  string
	Addr         string
	DomainsDir   string
	ExamplesDir  string
	QueryTimeout time.Duration
	MaxRows      int
	PoolSize     int
}

func Load() (Config, error) {
	c := Config{
		DatabaseURL: os.Getenv("HOOPAGATE_DATABASE_URL"),
		Addr:        getenv("HOOPAGATE_ADDR", ":8000"),
		DomainsDir:  getenv("HOOPAGATE_DOMAINS", "domains"),
		ExamplesDir: getenv("HOOPAGATE_EXAMPLES", "examples"),
	}

	if c.DatabaseURL == "" {
		return Config{}, errors.New("HOOPAGATE_DATABASE_URL не задан")
	}

	var err error

	if c.QueryTimeout, err = duration("HOOPAGATE_QUERY_TIMEOUT", 30*time.Second); err != nil {
		return Config{}, err
	}

	if c.MaxRows, err = positive("HOOPAGATE_MAX_ROWS", 1000); err != nil {
		return Config{}, err
	}

	if c.PoolSize, err = positive("HOOPAGATE_POOL_SIZE", 4); err != nil {
		return Config{}, err
	}

	return c, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func duration(key string, fallback time.Duration) (time.Duration, error) {
	text := os.Getenv(key)
	if text == "" {
		return fallback, nil
	}

	value, err := time.ParseDuration(text)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s: нужна положительная длительность, например 30s", key)
	}

	return value, nil
}

func positive(key string, fallback int) (int, error) {
	text := os.Getenv(key)
	if text == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(text)
	if err != nil || value < 1 {
		return 0, fmt.Errorf("%s: нужно целое число не меньше 1", key)
	}

	return value, nil
}
