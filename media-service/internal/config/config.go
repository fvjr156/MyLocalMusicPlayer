package config

import (
    "log"
    "os"
    "strconv"

    "github.com/joho/godotenv"
)

type Config struct {
    Port           string
    MusicDirectory string
    RedisHost      string
    RedisPort      string
    RedisPassword  string
    RedisDB        int
}

func LoadConfig() *Config {
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using environment variables")
    }

    port := os.Getenv("PORT")
    if port == "" {
        port = "3000"
    }

    musicDir := os.Getenv("MUSIC_DIRECTORY")
    if musicDir == "" {
        musicDir = "./music"
    }

    redisHost := os.Getenv("REDIS_HOST")
    if redisHost == "" {
        redisHost = "localhost"
    }

    redisPort := os.Getenv("REDIS_PORT")
    if redisPort == "" {
        redisPort = "6379"
    }

    redisPassword := os.Getenv("REDIS_PASSWORD")
    
    redisDB := 0
    if dbStr := os.Getenv("REDIS_DB"); dbStr != "" {
        if db, err := strconv.Atoi(dbStr); err == nil {
            redisDB = db
        }
    }

    return &Config{
        Port:           port,
        MusicDirectory: musicDir,
        RedisHost:      redisHost,
        RedisPort:      redisPort,
        RedisPassword:  redisPassword,
        RedisDB:        redisDB,
    }
}

func (c *Config) GetPort() int {
    port, err := strconv.Atoi(c.Port)
    if err != nil {
        return 3000
    }
    return port
}