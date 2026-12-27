package config

import (
	"os"
	"testing"
)

func TestSquareEnvironmentSettings(t *testing.T) {
	keys := []string{
		"ENV", "SQUARE_PAYMENTS_ENV", "SQUARE_CATALOG_TOKEN", "SQUARE_PAYMENTS_TOKEN",
		"SQUARE_WEBHOOK_SIGNATURE_KEY", "SQUARE_WEBHOOK_NOTIFICATION_URL",
		"SQUARE_TOKEN", "PROD_SQUARE_TOKEN", "TEST_SQUARE_WEBHOOK_SIGNATURE_KEY",
		"PROD_SQUARE_WEBHOOK_SIGNATURE_KEY", "TEST_SQUARE_WEBHOOK_NOTIFICATION_URL",
		"PROD_SQUARE_WEBHOOK_NOTIFICATION_URL",
	}
	for _, tt := range []struct {
		name    string
		values  map[string]string
		catalog string
		payment string
		webhook string
		url     string
		sandbox bool
		wantErr bool
	}{
		{
			name: "legacy development",
			values: map[string]string{"ENV": "DEV", "SQUARE_TOKEN": "dev-token",
				"TEST_SQUARE_WEBHOOK_SIGNATURE_KEY": "dev-key", "TEST_SQUARE_WEBHOOK_NOTIFICATION_URL": "dev-url"},
			catalog: "dev-token", webhook: "dev-key", url: "dev-url", sandbox: true,
		},
		{
			name: "neutral development",
			values: map[string]string{"ENV": "DEV", "SQUARE_CATALOG_TOKEN": "catalog-token",
				"SQUARE_TOKEN": "old-token", "SQUARE_WEBHOOK_SIGNATURE_KEY": "key",
				"SQUARE_WEBHOOK_NOTIFICATION_URL": "url"},
			catalog: "catalog-token", webhook: "key", url: "url", sandbox: true,
		},
		{
			name:    "neutral production",
			values:  map[string]string{"ENV": "PROD", "SQUARE_CATALOG_TOKEN": "catalog-token"},
			catalog: "catalog-token",
		},
		{
			name: "legacy live catalog with sandbox payments",
			values: map[string]string{"ENV": "PROD", "SQUARE_PAYMENTS_ENV": "sandbox",
				"PROD_SQUARE_TOKEN": "live-token", "SQUARE_TOKEN": "dev-token",
				"PROD_SQUARE_WEBHOOK_SIGNATURE_KEY": "live-key", "PROD_SQUARE_WEBHOOK_NOTIFICATION_URL": "live-url"},
			catalog: "live-token", payment: "dev-token", webhook: "live-key", url: "live-url", sandbox: true,
		},
		{
			name: "neutral names override legacy names",
			values: map[string]string{"ENV": "PROD", "SQUARE_PAYMENTS_ENV": "sandbox",
				"SQUARE_CATALOG_TOKEN": "catalog-token", "SQUARE_PAYMENTS_TOKEN": "payment-token",
				"PROD_SQUARE_TOKEN": "old-catalog", "SQUARE_TOKEN": "old-payment",
				"SQUARE_WEBHOOK_SIGNATURE_KEY": "key", "SQUARE_WEBHOOK_NOTIFICATION_URL": "url",
				"PROD_SQUARE_WEBHOOK_SIGNATURE_KEY": "old-key", "PROD_SQUARE_WEBHOOK_NOTIFICATION_URL": "old-url"},
			catalog: "catalog-token", payment: "payment-token", webhook: "key", url: "url", sandbox: true,
		},
		{
			name: "explicitly blank neutral settings do not fall back",
			values: map[string]string{"ENV": "PROD", "SQUARE_PAYMENTS_ENV": "sandbox",
				"SQUARE_CATALOG_TOKEN": "", "SQUARE_PAYMENTS_TOKEN": "", "SQUARE_WEBHOOK_SIGNATURE_KEY": "",
				"PROD_SQUARE_TOKEN": "old-catalog", "SQUARE_TOKEN": "old-payment", "PROD_SQUARE_WEBHOOK_SIGNATURE_KEY": "old-key"},
			sandbox: true,
		},
		{name: "unknown environment", values: map[string]string{"ENV": "STAGING"}, wantErr: true},
		{name: "unknown payment environment", values: map[string]string{"ENV": "PROD", "SQUARE_PAYMENTS_ENV": "other"}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range keys {
				t.Setenv(key, "")
				if err := os.Unsetenv(key); err != nil {
					t.Fatal(err)
				}

			}
			for key, value := range tt.values {
				t.Setenv(key, value)
			}
			got, err := configFromEnvironment()
			if (err != nil) != tt.wantErr {
				t.Fatalf("config error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got.SquareToken != tt.catalog || got.SquarePaymentsToken != tt.payment ||
				got.SquareWebhookSignatureKey != tt.webhook || got.SquareWebhookNotificationURL != tt.url ||
				got.SquarePaymentsSandbox != tt.sandbox {
				t.Fatal("Square environment settings did not match the test configuration")
			}
		})
	}
}

func TestNeutralBaseURLSupportsLegacyValues(t *testing.T) {
	t.Setenv("ENV", "DEV")
	t.Setenv("SQUARE_PAYMENTS_ENV", "")
	t.Setenv("DEV_BASE_URL", "old-dev")
	t.Setenv("PROD_BASE_URL", "old-prod")
	t.Setenv("BASE_URL", "")
	if err := os.Unsetenv("BASE_URL"); err != nil {
		t.Fatal(err)
	}
	config, err := configFromEnvironment()
	if err != nil || config.DevBaseURL != "old-dev" || config.ProdBaseURL != "old-prod" {
		t.Fatalf("legacy base URLs were not retained: %v", err)
	}
	t.Setenv("BASE_URL", "shared-url")
	config, err = configFromEnvironment()
	if err != nil || config.DevBaseURL != "shared-url" || config.ProdBaseURL != "shared-url" {
		t.Fatalf("neutral base URL was not used: %v", err)
	}
}
