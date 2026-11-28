package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

// LoadEnv reads the .env file into the process environment.
func LoadEnv() {
    v_err := godotenv.Load()
    if v_err != nil {
        log.Println("Warning: no .env file found, using system environment variables")
    }
}

// GetEnv returns an environment variable value, or the default when it is missing.
func GetEnv(p_key string, p_default_value string) string {
    v_value, v_exists := os.LookupEnv(p_key)
    if !v_exists {
        return p_default_value
    }
    return v_value
}
