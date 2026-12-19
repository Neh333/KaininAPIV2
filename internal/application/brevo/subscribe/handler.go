package subscribe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxBodySize = 1 << 20

type Handler struct {
	api API
}

func NewHandler(api API) *Handler {
	return &Handler{api: api}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (Result, error) {
	email := strings.TrimSpace(command.Email)
	if email == "" {
		return Result{}, errors.New("email is required")
	}

	listID := 4
	if h.api.ListID != nil {
		listID = *h.api.ListID
	}
	body := struct {
		Email   string `json:"email"`
		ListIDs []int  `json:"listIds"`
	}{
		Email:   email,
		ListIDs: []int{listID},
	}
	return send(ctx, h.api, http.MethodPost, "/contacts", body)
}

func send(ctx context.Context, api API, method, path string, body any) (Result, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return Result{}, fmt.Errorf("encode Brevo request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, method, api.BaseURL+path, bytes.NewReader(encoded))
	if err != nil {
		return Result{}, fmt.Errorf("create Brevo request: %w", err)
	}
	request.Header.Set("api-key", api.APIKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := api.Client.Do(request)
	if err != nil {
		return Result{}, fmt.Errorf("send Brevo request: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxBodySize+1))
	if err != nil {
		return Result{}, fmt.Errorf("read Brevo response: %w", err)
	}
	if len(responseBody) > maxBodySize {
		return Result{}, fmt.Errorf("Brevo response exceeded %d bytes", maxBodySize)
	}
	return Result{StatusCode: response.StatusCode, Body: responseBody}, nil
}
