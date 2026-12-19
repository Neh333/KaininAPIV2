package unsubscribe

import "net/http"

type Command struct {
	Email string
}

type Result struct {
	StatusCode int
	Body       []byte
}

type Client interface {
	Do(*http.Request) (*http.Response, error)
}

type API struct {
	APIKey  string
	BaseURL string
	Client  Client
	ListID  *int
}
