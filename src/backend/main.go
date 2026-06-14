package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"rule-config-workbench/api"
	"rule-config-workbench/store"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

func main() {
	cfg := loadConfig()

	pgStore, err := store.NewPostgresStore(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer pgStore.Close()

	redisStore, err := store.NewRedisStore(cfg.RedisAddr)
	if err != nil {
		log.Printf("warning: failed to connect to redis: %v (continuing without cache)", err)
		redisStore = nil
	}
	if redisStore != nil {
		defer redisStore.Close()
	}

	r := api.SetupRouter(pgStore, redisStore, cfg.APIPort, cfg.APIKey)
	log.Printf("server starting on port %s", cfg.APIPort)
	if err := r.Run(":" + cfg.APIPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	RedisAddr  string
	APIPort    string
	APIKey     string
}

type yamlConfig struct {
	Database struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
	} `yaml:"database"`
	Redis struct {
		Addr     string `yaml:"addr"`
		TTLHours int    `yaml:"ttl_hours"`
	} `yaml:"redis"`
	API struct {
		Port    string `yaml:"port"`
		LogLevel string `yaml:"log_level"`
	} `yaml:"api"`
}

func loadConfig() *Config {
	cfgFile := getEnv("CONFIG_FILE", "config.yaml")

	cfg := &yamlConfig{}
	if data, err := os.ReadFile(cfgFile); err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			log.Printf("warning: failed to parse config.yaml: %v (using env defaults)", err)
		} else {
			log.Printf("loaded config from %s", cfgFile)
		}
	} else {
		log.Printf("config.yaml not found at %s, using env defaults: %v", cfgFile, err)
	}

	// Base values from config.yaml; env vars override
	dbHost := cfg.Database.Host
	if dbHost == "" {
		dbHost = "localhost"
	}
	dbPort := fmt.Sprintf("%d", cfg.Database.Port)
	if dbPort == "0" || cfg.Database.Port == 0 {
		dbPort = "5432"
	}
	dbUser := cfg.Database.User
	if dbUser == "" {
		dbUser = "postgres"
	}
	dbPassword := cfg.Database.Password
	if dbPassword == "" {
		dbPassword = "postgres"
	}
	dbName := cfg.Database.Name
	if dbName == "" {
		dbName = "rule_config_workbench"
	}
	redisAddr := cfg.Redis.Addr
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	apiPort := cfg.API.Port
	if apiPort == "" {
		apiPort = "8080"
	}

	return &Config{
		DBHost:     getEnv("DB_HOST", dbHost),
		DBPort:     getEnv("DB_PORT", dbPort),
		DBUser:     getEnv("DB_USER", dbUser),
		DBPassword: getEnv("DB_PASSWORD", dbPassword),
		DBName:     getEnv("DB_NAME", dbName),
		RedisAddr:  getEnv("REDIS_ADDR", redisAddr),
		APIPort:    getEnv("API_PORT", apiPort),
		APIKey:     getEnv("API_KEY", "dev-api-key"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

var _ = gin.ReleaseMode