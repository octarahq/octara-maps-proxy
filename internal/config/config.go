package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Env struct {
	Port       int    `env:"PORT"`
	PrimApiKey string `env:"PRIM_API_KEY"`
}

func Parse() (Env, error) {
	if err := godotenv.Load(); err != nil {
		return Env{}, fmt.Errorf("Cannot load .env: %w", err)
	}

	var cfg Env
	err := env.Parse(&cfg)

	if err != nil {
		return Env{}, err
	}

	return cfg, nil
}
