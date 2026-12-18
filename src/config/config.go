package config

import (
	"encoding/base64"
	"fmt"
	"net/url"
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
	PublicKey    string
	AppPubKey    string
	// AllowInsecure permits ws:// and http:// URLs. Local development only.
	AllowInsecure bool
}

// KeySize is the length of a NaCl box key in bytes.
const KeySize = 32

// LoadConfig initializes configuration with env variables or default values
func LoadConfig() *Config {
	return &Config{
		WebSocketURL:  getEnv("WEBSOCKET_URL", ""),
		WebhookURL:    getEnv("WEBHOOK_URL", ""),
		BatchSize:     getEnv("BATCH_SIZE", "50"),
		JobId:         getJobID(),
		PrivateKey:    getEnv("SIGNAL_PRIVATE_KEY", ""),
		PublicKey:     getEnv("SIGNAL_PUBLIC_KEY", ""),
		AppPubKey:     getEnv("APP_PUBLIC_KEY", ""),
		AllowInsecure: getEnv("ALLOW_INSECURE_TRANSPORT", "") == "true",
	}
}

// Validate reports the settings the client cannot run without. There are
// no fallback addresses or keys: a missing or malformed setting stops the
// client at startup instead of sending captured messages somewhere
// unintended, in cleartext, or sealed with an all-zero key.
func (c *Config) Validate() error {
	settings := []struct{ name, value string }{
		{"WEBSOCKET_URL", c.WebSocketURL},
		{"WEBHOOK_URL", c.WebhookURL},
		{"SIGNAL_PRIVATE_KEY", c.PrivateKey},
		{"SIGNAL_PUBLIC_KEY", c.PublicKey},
		{"APP_PUBLIC_KEY", c.AppPubKey},
	}
	var missing []string
	for _, s := range settings {
		if s.value == "" {
			missing = append(missing, s.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	var problems []string
	if err := checkScheme(c.WebSocketURL, "wss", "ws", c.AllowInsecure); err != nil {
		problems = append(problems, "WEBSOCKET_URL "+err.Error())
	}
	if err := checkScheme(c.WebhookURL, "https", "http", c.AllowInsecure); err != nil {
		problems = append(problems, "WEBHOOK_URL "+err.Error())
	}
	for _, s := range settings[2:] {
		if err := checkKey(s.value); err != nil {
			problems = append(problems, s.name+" "+err.Error())
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("invalid configuration: %s", strings.Join(problems, "; "))
	}
	return nil
}

// checkScheme requires the secure scheme. The plain one is accepted only
// when ALLOW_INSECURE_TRANSPORT=true.
func checkScheme(raw, secure, plain string, allowInsecure bool) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("is not a valid URL")
	}
	switch strings.ToLower(u.Scheme) {
	case secure:
		return nil
	case plain:
		if allowInsecure {
			return nil
		}
		return fmt.Errorf("must use %s:// (set ALLOW_INSECURE_TRANSPORT=true for local development only)", secure)
	default:
		return fmt.Errorf("must use %s://", secure)
	}
}

// checkKey requires standard base64 that decodes to exactly KeySize bytes.
func checkKey(b64 string) error {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return fmt.Errorf("is not valid base64")
	}
	if len(raw) != KeySize {
		return fmt.Errorf("must decode to %d bytes, got %d", KeySize, len(raw))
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
