package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Port      string `mapstructure:"PORT"`
	DBHost    string `mapstructure:"DB_HOST"`
	DBPort    string `mapstructure:"DB_PORT"`
	DBUser    string `mapstructure:"DB_USER"`
	DBPass    string `mapstructure:"DB_PASS"`
	DBName    string `mapstructure:"DB_NAME"`
	JWTSecret string `mapstructure:"JWT_SECRET"`

	// RedisURL turns the cache into a shared one. Empty keeps it in-process.
	RedisURL string `mapstructure:"REDIS_URL"`

	// SeedAdmin creates the bootstrap administrator when no admin exists yet.
	SeedAdminEmail    string `mapstructure:"SEED_ADMIN_EMAIL"`
	SeedAdminPassword string `mapstructure:"SEED_ADMIN_PASSWORD"`
	// SeedDemo fills an empty database with a complete example championship.
	SeedDemo bool `mapstructure:"SEED_DEMO"`
}

var AppConfig *Config

func LoadConfig() {
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "postgres")
	viper.SetDefault("DB_PASS", "postgres")
	viper.SetDefault("DB_NAME", "copafutbol")
	viper.SetDefault("JWT_SECRET", "supersecret")
	viper.SetDefault("SEED_ADMIN_EMAIL", "admin@copafutbol.local")
	viper.SetDefault("SEED_ADMIN_PASSWORD", "admin123")
	viper.SetDefault("SEED_DEMO", false)
	viper.SetDefault("REDIS_URL", "")

	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Println("No .env file found, using defaults and environment variables")
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
	}

	AppConfig = &config
}
