package config

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

var (
    once     sync.Once
    instance *Config
)

func GetConfig() *Config {
    once.Do(func() {
        instance = LoadConfig() // or read and parse file
    })
    return instance
}

// Config holds all the configuration values used throughout the app
type Config struct {
	WebSocketURL string
	WebhookURL   string
	BatchSize    string
	JobId        string
	PrivateKey   string
	PublicKey	 string
	AppPubKey    string
}

// LoadConfig initializes configuration with env variables or default values
func LoadConfig() *Config {
	return &Config{
		WebSocketURL: getEnv("WEBSOCKET_URL", ""),
		WebhookURL:   getEnv("WEBHOOK_URL", ""),
		BatchSize:    getEnv("BATCH_SIZE", "50"),
		JobId:        getJobID(),
		PrivateKey:   getEnv("SIGNAL_PRIVATE_KEY", ""),
		PublicKey:    getEnv("SIGNAL_PUBLIC_KEY", ""),
		AppPubKey:    getEnv("APP_PUBLIC_KEY", ""),
	}
}

// Validate reports the settings the client cannot run without. There are
// no fallback addresses: a missing URL stops the client at startup instead
// of sending captured messages somewhere unintended.
func (c *Config) Validate() error {
	var missing []string
	if c.WebSocketURL == "" {
		missing = append(missing, "WEBSOCKET_URL")
	}
	if c.WebhookURL == "" {
		missing = append(missing, "WEBHOOK_URL")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	return nil
}

// getEnv returns the value of the environment variable or a default if not set
func getEnv(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}

func getJobID() string {
	envJobID := os.Getenv("JOB_ID")
	if envJobID != "" {
		return envJobID
	}
	ts := time.Now().Format("20060102150405")
	return ts
}
