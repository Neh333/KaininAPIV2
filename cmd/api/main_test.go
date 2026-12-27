package main

import (
	"testing"

	"github.com/neh333/KaininAPIV2/config"
	"github.com/square/square-go-sdk/v5"
)

func TestSquareSettingsForEnv(t *testing.T) {
	tests := []struct {
		name    string
		env     config.EnvType
		baseURL string
		wantErr bool
	}{
		{
			name:    "development",
			env:     config.DEV_ENV,
			baseURL: square.Environments.Sandbox,
		},
		{
			name:    "production",
			env:     config.PROD_ENV,
			baseURL: square.Environments.Production,
		},
		{name: "unknown environment", env: "STAGING", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseURL, err := squareSettingsForEnv(tt.env)
			if (err != nil) != tt.wantErr {
				t.Fatalf("squareSettingsForEnv(%q) error = %v, wantErr %v", tt.env, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if baseURL != tt.baseURL {
				t.Fatalf("squareSettingsForEnv(%q) = %q, want %q", tt.env, baseURL, tt.baseURL)
			}
		})
	}
}

func TestNewSquareClientRequiresToken(t *testing.T) {
	if _, err := newSquareClient(config.DEV_ENV, " "); err == nil {
		t.Fatal("newSquareClient() error = nil, want missing token error")
	}
}

func TestNewSquareClientUsesConfiguredToken(t *testing.T) {
	if _, err := newSquareClient(config.DEV_ENV, "test-square-token"); err != nil {
		t.Fatalf("newSquareClient() error = %v", err)
	}
}
