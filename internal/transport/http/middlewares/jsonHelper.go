package middlewares

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const maxJSONRequestBody = 64 << 10

var (
	errEmptyJSONRequest   = errors.New("request body is empty")
	errMultipleJSONValues = errors.New("request body contains multiple JSON values")
)

func DecodeJSONRequest[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var request T
	if r.Body == nil {
		return request, errEmptyJSONRequest
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return request, fmt.Errorf("decode request body: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return request, errMultipleJSONValues
		}
		return request, fmt.Errorf("decode trailing request body data: %w", err)
	}

	return request, nil
}
