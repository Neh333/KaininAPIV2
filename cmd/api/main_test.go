package main

import (
	"testing"

	"github.com/neh333/KaininAPIV2/config"
	"github.com/square/square-go-sdk/v5"
)

func TestSquareSettingsForEnv(t *testing.T) {
	tests := []struct {
		name      string
		env       config.EnvType
		tokenName string
		baseURL   string
		wantErr   bool
	}{
		{
			name:      "development",
			env:       config.DEV_ENV,
			tokenName: "SQUARE_TOKEN",
			baseURL:   square.Environments.Sandbox,
		},
		{
			name:      "production",
			env:       config.PROD_ENV,
			tokenName: "PROD_SQUARE_TOKEN",
			baseURL:   square.Environments.Production,
		},
		{name: "unknown environment", env: "STAGING", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenName, baseURL, err := squareSettingsForEnv(tt.env)
			if (err != nil) != tt.wantErr {
				t.Fatalf("squareSettingsForEnv(%q) error = %v, wantErr %v", tt.env, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if tokenName != tt.tokenName || baseURL != tt.baseURL {
				t.Fatalf("squareSettingsForEnv(%q) = (%q, %q), want (%q, %q)",
					tt.env, tokenName, baseURL, tt.tokenName, tt.baseURL)
			}
		})
	}
}

func TestNewSquareClientRequiresEnvironmentToken(t *testing.T) {
	t.Setenv("SQUARE_TOKEN", " ")

	if _, err := newSquareClient(config.DEV_ENV); err == nil {
		t.Fatal("newSquareClient() error = nil, want missing token error")
	}
}

func TestNewSquareClientUsesEnvironmentToken(t *testing.T) {
	t.Setenv("SQUARE_TOKEN", "test-square-token")

	if _, err := newSquareClient(config.DEV_ENV); err != nil {
		t.Fatalf("newSquareClient() error = %v", err)
	}
}
