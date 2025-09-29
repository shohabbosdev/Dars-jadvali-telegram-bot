package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramToken string
	APIBaseURL    string
	APIToken      string
	DatabasePath  string
	ChannelName   string
	AdminID       int64
}

func LoadConfig() (*Config, error) {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		// If .env file doesn't exist, we'll use environment variables
	}

	// Parse admin ID
	adminID, err := strconv.ParseInt(os.Getenv("ADMIN_ID"), 10, 64)
	if err != nil {
		adminID = 0 // Default to 0 if not set or invalid
	}

	config := &Config{
		TelegramToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		APIBaseURL:    os.Getenv("API_BASE_URL"),
		APIToken:      os.Getenv("API_AUTH_TOKEN"),
		DatabasePath:  os.Getenv("DATABASE_PATH"),
		ChannelName:   os.Getenv("CHANNEL_NAME"),
		AdminID:       adminID,
	}

	// Set default values if not provided
	if config.DatabasePath == "" {
		config.DatabasePath = "./users.db"
	}

	if config.ChannelName == "" {
		config.ChannelName = "@rttm_jbnuu"
	}

	return config, nil
}
