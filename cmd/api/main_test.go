package main

import (
	"testing"

	"github.com/neh333/KaininAPIV2/config"
	"github.com/square/square-go-sdk/v5"
)

func TestSquareSettingsForEnv(t *testing.T) {
	tests := []struct {
		name       string
		env        config.EnvType
		secretName string
		baseURL    string
		wantErr    bool
	}{
		{
			name:       "development",
			env:        config.DEV_ENV,
			secretName: "SquareDevToken",
			baseURL:    square.Environments.Sandbox,
		},
		{
			name:       "production",
			env:        config.PROD_ENV,
			secretName: "SquareProdToken",
			baseURL:    square.Environments.Production,
		},
		{name: "unknown environment", env: "STAGING", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			secretName, baseURL, err := squareSettingsForEnv(tt.env)
			if (err != nil) != tt.wantErr {
				t.Fatalf("squareSettingsForEnv(%q) error = %v, wantErr %v", tt.env, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if secretName != tt.secretName || baseURL != tt.baseURL {
				t.Fatalf("squareSettingsForEnv(%q) = (%q, %q), want (%q, %q)",
					tt.env, secretName, baseURL, tt.secretName, tt.baseURL)
			}
		})
	}
}
