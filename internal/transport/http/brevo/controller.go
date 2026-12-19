package brevo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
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

type Controller struct {
	apiKey     string
	baseURL    string
	client     *http.Client
	dispatcher brevoapp.Dispatcher
}

func NewController(apiKey string) *Controller {
	controller := &Controller{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
	controller.dispatcher = brevoapp.NewDirectDispatcher(controller.apiKey, controller.baseURL, controller.client)
	return controller
}

func RegisterRoutes(router chi.Router, apiKey string) {
	controller := NewController(apiKey)
	if err := brevoapp.RegisterHandlers(controller.apiKey, controller.baseURL, controller.client); err != nil {
		panic(err)
	}
	controller.dispatcher = brevoapp.GoMediatRDispatcher{}
	router.Post("/api/brevo/subscribe", controller.Subscribe)
	router.Get("/api/brevo/verified", controller.GetContacts)
	router.Post("/api/brevo/unsubscribe", controller.Unsubscribe)
}

func (h *Controller) Subscribe(w http.ResponseWriter, r *http.Request) {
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

func (h *Controller) GetContacts(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if value := r.URL.Query().Get("limit"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			limit = parsed
		}
	}
	if _, err := h.dispatcher.GetVerifiedContacts(r.Context(), limit); err != nil {
		http.Error(w, "Retrieving verified contacts is not implemented.", http.StatusNotImplemented)
		return
	}
	http.Error(w, "Retrieving verified contacts is not implemented.", http.StatusNotImplemented)
}

func (h *Controller) Unsubscribe(w http.ResponseWriter, r *http.Request) {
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

func (h *Controller) updateDirectDispatcher() {
	if dispatcher, ok := h.dispatcher.(*brevoapp.DirectDispatcher); ok {
		dispatcher.SetConfig(h.apiKey, h.baseURL, h.client)
	}
}

func (h *Controller) ensureConfigured(w http.ResponseWriter) bool {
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
