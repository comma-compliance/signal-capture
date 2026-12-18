package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

// setValid sets every required variable to a valid value.
func setValid(t *testing.T) {
	t.Helper()
	key := make([]byte, KeySize)
	for i := range key {
		key[i] = byte(i + 1)
	}
	testKey := base64.StdEncoding.EncodeToString(key)
	t.Setenv("WEBSOCKET_URL", "wss://app.example.test/cable")
	t.Setenv("WEBHOOK_URL", "https://app.example.test/webhooks/incoming/signal_webhooks")
	t.Setenv("SIGNAL_PRIVATE_KEY", testKey)
	t.Setenv("SIGNAL_PUBLIC_KEY", testKey)
	t.Setenv("APP_PUBLIC_KEY", testKey)
	t.Setenv("ALLOW_INSECURE_TRANSPORT", "")
}

func expectError(t *testing.T, want ...string) {
	t.Helper()
	err := LoadConfig().Validate()
	if err == nil {
		t.Fatalf("expected an error containing %q, got nil", want)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error %q does not contain %q", err.Error(), w)
		}
	}
}

func TestLoadConfigHasNoFallbackURLs(t *testing.T) {
	setValid(t)
	t.Setenv("WEBSOCKET_URL", "")
	t.Setenv("WEBHOOK_URL", "")

	cfg := LoadConfig()
	if cfg.WebSocketURL != "" || cfg.WebhookURL != "" {
		t.Fatalf("expected no fallback URLs, got %q and %q", cfg.WebSocketURL, cfg.WebhookURL)
	}
	expectError(t, "WEBSOCKET_URL", "WEBHOOK_URL")
}

func TestValidateAcceptsAValidConfig(t *testing.T) {
	setValid(t)
	if err := LoadConfig().Validate(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidateNamesEachMissingSetting(t *testing.T) {
	for _, name := range []string{"WEBSOCKET_URL", "WEBHOOK_URL", "SIGNAL_PRIVATE_KEY", "SIGNAL_PUBLIC_KEY", "APP_PUBLIC_KEY"} {
		t.Run(name, func(t *testing.T) {
			setValid(t)
			t.Setenv(name, "")
			expectError(t, "missing required environment variables", name)
		})
	}
}

func TestValidateRefusesPlaintextURLs(t *testing.T) {
	cases := map[string]string{
		"WEBSOCKET_URL": "ws://app.example.test/cable",
		"WEBHOOK_URL":   "http://app.example.test/webhooks/incoming/signal_webhooks",
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			setValid(t)
			t.Setenv(name, value)
			expectError(t, name, "ALLOW_INSECURE_TRANSPORT")
		})
	}
}

func TestValidateAllowsPlaintextURLsWithTheDevFlag(t *testing.T) {
	setValid(t)
	t.Setenv("WEBSOCKET_URL", "ws://localhost:3000/cable")
	t.Setenv("WEBHOOK_URL", "http://localhost:3000/webhooks/incoming/signal_webhooks")
	t.Setenv("ALLOW_INSECURE_TRANSPORT", "true")
	if err := LoadConfig().Validate(); err != nil {
		t.Fatalf("expected no error with ALLOW_INSECURE_TRANSPORT=true, got %v", err)
	}
}

func TestValidateRefusesOtherSchemesAndBadURLs(t *testing.T) {
	cases := map[string][2]string{
		"websocket over https": {"WEBSOCKET_URL", "https://app.example.test/cable"},
		"webhook over ftp":     {"WEBHOOK_URL", "ftp://app.example.test/hook"},
		"webhook without host": {"WEBHOOK_URL", "https:///hook"},
	}
	for label, c := range cases {
		t.Run(label, func(t *testing.T) {
			setValid(t)
			t.Setenv("ALLOW_INSECURE_TRANSPORT", "true")
			t.Setenv(c[0], c[1])
			expectError(t, c[0])
		})
	}
}

func TestValidateRefusesMalformedKeys(t *testing.T) {
	short := base64.StdEncoding.EncodeToString(make([]byte, 16))
	long := base64.StdEncoding.EncodeToString(make([]byte, 64))
	for _, name := range []string{"SIGNAL_PRIVATE_KEY", "SIGNAL_PUBLIC_KEY", "APP_PUBLIC_KEY"} {
		for label, value := range map[string]string{"short": short, "long": long, "not base64": "not-base64!"} {
			t.Run(name+" "+label, func(t *testing.T) {
				setValid(t)
				t.Setenv(name, value)
				expectError(t, "invalid configuration", name)
			})
		}
	}
}
