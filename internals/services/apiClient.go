package services

import (
	"net/http"
	"time"
)

const (
	baseURL = "https://groupietrackers.herokuapp.com/api"
)

type APIClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewAPIClient() *APIClient {
	return &APIClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    baseURL,
	}
}
