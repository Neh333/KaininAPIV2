package brevo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	brevoapp "github.com/neh333/KaininAPIV2/internal/application/brevo"
	"github.com/sirupsen/logrus"
)

const (
	baseURL = "https://api.brevo.com/v3"
	listID  = 4
)

type Handler struct {
	apiKey     string
	baseURL    string
	client     *http.Client
	dispatcher brevoapp.Dispatcher
}

func NewHandler(apiKey string) *Handler {
	handler := &Handler{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
	handler.dispatcher = brevoapp.NewDirectDispatcher(handler.apiKey, handler.baseURL, handler.client)
	return handler
}

func RegisterRoutes(router chi.Router, apiKey string) {
	handler := NewHandler(apiKey)
	if err := brevoapp.RegisterHandlers(handler.apiKey, handler.baseURL, handler.client); err != nil {
		panic(err)
	}
	handler.dispatcher = brevoapp.GoMediatRDispatcher{}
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
	h.updateDirectDispatcher()

	result, err := h.dispatcher.Subscribe(r.Context(), email)
	if err != nil {
		logrus.WithError(err).Error("Brevo subscribe request failed")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if result.StatusCode < http.StatusOK || result.StatusCode >= http.StatusMultipleChoices {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("Brevo error: %s - %s", http.StatusText(result.StatusCode), string(result.Body)),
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
	h.updateDirectDispatcher()

	result, err := h.dispatcher.Unsubscribe(r.Context(), email)
	if err != nil {
		logrus.WithError(err).Error("Brevo unsubscribe request failed")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if result.StatusCode < http.StatusOK || result.StatusCode >= http.StatusMultipleChoices {
		writeJSON(w, result.StatusCode, map[string]string{"error": string(result.Body)})
		return
	}

	var response any
	if len(bytes.TrimSpace(result.Body)) != 0 {
		if err := json.Unmarshal(result.Body, &response); err != nil {
			response = string(result.Body)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message":    fmt.Sprintf("Contact '%s' removed from KaininStore list in Brevo.", email),
		"statusCode": result.StatusCode,
		"response":   response,
	})
}

func (h *Handler) updateDirectDispatcher() {
	if dispatcher, ok := h.dispatcher.(*brevoapp.DirectDispatcher); ok {
		dispatcher.SetConfig(h.apiKey, h.baseURL, h.client)
	}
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

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		logrus.WithError(err).Error("Failed to write Brevo response")
	}
}
