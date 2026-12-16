package config

import (
	"strings"
	"testing"
)

func TestLoadConfigHasNoFallbackURLs(t *testing.T) {
	t.Setenv("WEBSOCKET_URL", "")
	t.Setenv("WEBHOOK_URL", "")

	cfg := LoadConfig()
	if cfg.WebSocketURL != "" || cfg.WebhookURL != "" {
		t.Fatalf("expected no fallback URLs, got %q and %q", cfg.WebSocketURL, cfg.WebhookURL)
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected an error when both URLs are unset")
	}
	for _, name := range []string{"WEBSOCKET_URL", "WEBHOOK_URL"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not name %s", err.Error(), name)
		}
	}
}

func TestValidateAcceptsConfiguredURLs(t *testing.T) {
	t.Setenv("WEBSOCKET_URL", "wss://app.example.test/cable")
	t.Setenv("WEBHOOK_URL", "https://app.example.test/webhooks/incoming/signal_webhooks")

	if err := LoadConfig().Validate(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidateNamesEachMissingURL(t *testing.T) {
	cases := map[string][2]string{
		"WEBSOCKET_URL": {"", "https://app.example.test/webhooks/incoming/signal_webhooks"},
		"WEBHOOK_URL":   {"wss://app.example.test/cable", ""},
	}
	for missing, urls := range cases {
		t.Setenv("WEBSOCKET_URL", urls[0])
		t.Setenv("WEBHOOK_URL", urls[1])
		err := LoadConfig().Validate()
		if err == nil || !strings.Contains(err.Error(), missing) {
			t.Errorf("expected an error naming %s, got %v", missing, err)
		}
	}
}
