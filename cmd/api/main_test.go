package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/neh333/KaininAPIV2/config"
	"github.com/square/square-go-sdk/v5"
	"github.com/supertokens/supertokens-golang/recipe/session/sessmodels"
	"github.com/supertokens/supertokens-golang/supertokens"
)

func TestProvisionUserBeforeSession(t *testing.T) {
	type contextKey struct{}
	request := httptest.NewRequest("POST", "/auth/signup", nil)
	request = request.WithContext(context.WithValue(request.Context(), contextKey{}, "request context"))
	userContext := supertokens.UserContext(&map[string]interface{}{
		"_default": map[string]interface{}{"request": request},
	})
	failProvisioning := true
	provisionCalls, sessionCalls := 0, 0
	create := func(userID string, accessTokenPayload, sessionData map[string]interface{}, disableAntiCSRF *bool, tenantID string, gotContext supertokens.UserContext) (sessmodels.SessionContainer, error) {
		sessionCalls++
		if userID != "user-1" || tenantID != "public" || gotContext != userContext ||
			accessTokenPayload["claim"] != "value" || sessionData["data"] != "value" || disableAntiCSRF == nil || !*disableAntiCSRF {
			t.Error("session arguments were not preserved")
		}
		return nil, nil
	}
	override := provisionUserBeforeSession(func(ctx context.Context, userID string) error {
		provisionCalls++
		if userID != "user-1" || ctx.Value(contextKey{}) != "request context" {
			t.Error("user ID or request context was not passed to provisioning")
		}
		if failProvisioning {
			return errors.New("database unavailable")
		}
		return nil
	})(sessmodels.RecipeInterface{CreateNewSession: &create})

	antiCSRF := true
	call := func() error {
		_, err := (*override.CreateNewSession)("user-1", map[string]interface{}{"claim": "value"}, map[string]interface{}{"data": "value"}, &antiCSRF, "public", userContext)
		return err
	}
	if err := call(); err == nil || strings.Contains(err.Error(), "database unavailable") {
		t.Fatalf("expected a safe provisioning error, got %v", err)
	}
	if sessionCalls != 0 {
		t.Fatal("session was created despite provisioning failure")
	}
	failProvisioning = false
	if err := call(); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if provisionCalls != 2 || sessionCalls != 1 {
		t.Fatalf("got %d provisioning calls and %d session calls", provisionCalls, sessionCalls)
	}
}

func TestProvisionUserBeforeSessionWithoutRequest(t *testing.T) {
	create := func(string, map[string]interface{}, map[string]interface{}, *bool, string, supertokens.UserContext) (sessmodels.SessionContainer, error) {
		return nil, nil
	}
	called := false
	override := provisionUserBeforeSession(func(ctx context.Context, userID string) error {
		called = true
		if ctx == nil || userID != "user-2" {
			t.Error("expected a context and the session user ID")
		}
		return nil
	})(sessmodels.RecipeInterface{CreateNewSession: &create})
	if _, err := (*override.CreateNewSession)("user-2", nil, nil, nil, "public", nil); err != nil || !called {
		t.Fatalf("provisioning without a request failed: called=%v err=%v", called, err)
	}
}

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
