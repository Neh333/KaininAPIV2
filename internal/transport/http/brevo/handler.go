package brevo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

const (
	baseURL     = "https://api.brevo.com/v3"
	listID      = 4
	maxBodySize = 1 << 20
)

type Handler struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewHandler(apiKey string) *Handler {
	return &Handler{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func RegisterRoutes(router chi.Router, apiKey string) {
	handler := NewHandler(apiKey)
	router.Post("/api/brevo/subscribe", handler.Subscribe)
	router.Get("/api/brevo/verified", handler.GetContacts)
	router.Post("/api/brevo/unsubscribe", handler.Unsubscribe)
}

func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	if email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Email is required."})
		return
	}
	if !h.ensureConfigured(w) {
		return
	}

	body := struct {
		Email   string `json:"email"`
		ListIDs []int  `json:"listIds"`
	}{
		Email:   email,
		ListIDs: []int{listID},
	}

	status, responseBody, err := h.request(r, http.MethodPost, "/contacts", body)
	if err != nil {
		logrus.WithError(err).Error("Brevo subscribe request failed")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("Brevo error: %s - %s", http.StatusText(status), string(responseBody)),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Email subscribed successfully. Added to list.",
	})
}

func (h *Handler) GetContacts(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "Retrieving verified contacts is not implemented.", http.StatusNotImplemented)
}

func (h *Handler) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	if email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Email is required."})
		return
	}
	if !h.ensureConfigured(w) {
		return
	}

	body := struct {
		Emails []string `json:"emails"`
	}{Emails: []string{email}}
	path := "/contacts/lists/" + strconv.Itoa(listID) + "/contacts/remove"

	status, responseBody, err := h.request(r, http.MethodPost, path, body)
	if err != nil {
		logrus.WithError(err).Error("Brevo unsubscribe request failed")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		writeJSON(w, status, map[string]string{"error": string(responseBody)})
		return
	}

	var response any
	if len(bytes.TrimSpace(responseBody)) != 0 {
		if err := json.Unmarshal(responseBody, &response); err != nil {
			response = string(responseBody)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message":    fmt.Sprintf("Contact '%s' removed from KaininStore list in Brevo.", email),
		"statusCode": status,
		"response":   response,
	})
}

func (h *Handler) ensureConfigured(w http.ResponseWriter) bool {
	if h.apiKey == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "Brevo API access is not configured.",
		})
		return false
	}
	return true
}

func (h *Handler) request(r *http.Request, method, path string, body any) (int, []byte, error) {
	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return 0, nil, fmt.Errorf("encode Brevo request: %w", err)
		}
		requestBody = bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(r.Context(), method, h.baseURL+path, requestBody)
	if err != nil {
		return 0, nil, fmt.Errorf("create Brevo request: %w", err)
	}
	request.Header.Set("api-key", h.apiKey)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := h.client.Do(request)
	if err != nil {
		return 0, nil, fmt.Errorf("send Brevo request: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxBodySize+1))
	if err != nil {
		return response.StatusCode, nil, fmt.Errorf("read Brevo response: %w", err)
	}
	if len(responseBody) > maxBodySize {
		return response.StatusCode, nil, fmt.Errorf("Brevo response exceeded %d bytes", maxBodySize)
	}
	return response.StatusCode, responseBody, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		logrus.WithError(err).Error("Failed to write Brevo response")
	}
}
