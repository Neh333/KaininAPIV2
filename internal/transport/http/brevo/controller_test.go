package brevo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSubscribeCreatesContactInConfiguredList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v3/contacts" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("api-key") != "test-api-key" {
			t.Errorf("expected api-key header, got %q", r.Header.Get("api-key"))
		}

		var body struct {
			Email   string `json:"email"`
			ListIDs []int  `json:"listIds"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		if body.Email != "person@example.com" || len(body.ListIDs) != 1 || body.ListIDs[0] != listID {
			t.Errorf("unexpected request body: %+v", body)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	controller := NewController("test-api-key")
	controller.baseURL = server.URL + "/v3"
	controller.client = server.Client()
	request := httptest.NewRequest(http.MethodPost, "/api/brevo/subscribe?email=person%40example.com", nil)
	response := httptest.NewRecorder()

	controller.Subscribe(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}
}

func TestSubscribeRejectsMissingEmailAndMissingConfiguration(t *testing.T) {
	tests := []struct {
		name       string
		controller *Controller
		target     string
		wantStatus int
	}{
		{
			name:       "missing email",
			controller: NewController("test-api-key"),
			target:     "/api/brevo/subscribe",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing api key",
			controller: NewController(" "),
			target:     "/api/brevo/subscribe?email=person%40example.com",
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			tt.controller.Subscribe(response, httptest.NewRequest(http.MethodPost, tt.target, nil))
			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestUnsubscribeRemovesEmailFromConfiguredList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v3/contacts/lists/4/contacts/remove" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		var body struct {
			Emails []string `json:"emails"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		if len(body.Emails) != 1 || body.Emails[0] != "person@example.com" {
			t.Errorf("unexpected request body: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	controller := NewController("test-api-key")
	controller.baseURL = server.URL + "/v3"
	controller.client = server.Client()
	request := httptest.NewRequest(http.MethodPost, "/api/brevo/unsubscribe?email=person%40example.com", nil)
	response := httptest.NewRecorder()

	controller.Unsubscribe(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}
	var body struct {
		StatusCode int `json:"statusCode"`
		Response   struct {
			Success bool `json:"success"`
		} `json:"response"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if body.StatusCode != http.StatusOK || !body.Response.Success {
		t.Fatalf("unexpected unsubscribe response: %+v", body)
	}
}

func TestGetContactsReturnsNotImplemented(t *testing.T) {
	response := httptest.NewRecorder()

	NewController("test-api-key").GetContacts(response, httptest.NewRequest(http.MethodGet, "/api/brevo/verified", nil))

	if response.Code != http.StatusNotImplemented {
		t.Fatalf("expected status %d, got %d", http.StatusNotImplemented, response.Code)
	}
}
