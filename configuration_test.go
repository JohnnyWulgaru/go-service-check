package main

import (
	"encoding/json"
	"testing"
)

func TestConfiguration_IsValid(t *testing.T) {
	tests := []struct {
		name      string
		config    Configuration
		wantValid bool
		wantMsg   string
	}{
		{
			name: "valid configuration",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "https://example.com", Env: "prod", Healthy: true},
					{Name: "service2", URL: "https://test.com", Env: "dev", Healthy: false},
				},
			},
			wantValid: true,
			wantMsg:   "",
		},
		{
			name: "empty service name",
			config: Configuration{
				Services: []Service{
					{Name: "", URL: "https://example.com", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "service name is empty",
		},
		{
			name: "duplicate service names",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "https://example.com", Env: "prod", Healthy: true},
					{Name: "service1", URL: "https://test.com", Env: "dev", Healthy: false},
				},
			},
			wantValid: false,
			wantMsg:   "duplicate service name: service1",
		},
		{
			name: "empty URL",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "service URL is empty for service: service1",
		},
		{
			name: "invalid URL - no scheme",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "example.com", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "invalid service URL for service: service1 -> example.com",
		},
		{
			name: "invalid URL - no host",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "https://", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "invalid service URL for service: service1 -> https://",
		},
		{
			name: "invalid URL - malformed",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "://invalid", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "invalid service URL for service: service1 -> ://invalid",
		},
		{
			name: "empty env",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "https://example.com", Env: "", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "service env is empty for service: service1",
		},
		{
			name: "multiple validation errors - first error returned",
			config: Configuration{
				Services: []Service{
					{Name: "", URL: "https://example.com", Env: "prod", Healthy: true},
					{Name: "service2", URL: "", Env: "dev", Healthy: false},
				},
			},
			wantValid: false,
			wantMsg:   "service name is empty",
		},
		{
			name:      "empty services list",
			config:    Configuration{Services: []Service{}},
			wantValid: true,
			wantMsg:   "",
		},
		{
			name: "valid URL with port",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "https://example.com:8080", Env: "prod", Healthy: true},
				},
			},
			wantValid: true,
			wantMsg:   "",
		},
		{
			name: "valid URL with path",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "https://example.com/api/v1", Env: "prod", Healthy: true},
				},
			},
			wantValid: true,
			wantMsg:   "",
		},
		{
			name: "invalid URL scheme - ftp",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "ftp://example.com", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "invalid service URL scheme for service: service1 -> ftp://example.com",
		},
		{
			name: "invalid URL scheme - file",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "file:///path/to/file", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			// file:// URLs fail the host check before scheme check, since they don't have a host
			wantMsg: "invalid service URL for service: service1 -> file:///path/to/file",
		},
		{
			name: "invalid URL scheme - ws",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "ws://example.com", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "invalid service URL scheme for service: service1 -> ws://example.com",
		},
		{
			name: "invalid URL scheme - wss",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "wss://example.com", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "invalid service URL scheme for service: service1 -> wss://example.com",
		},
		{
			name: "invalid URL scheme - custom",
			config: Configuration{
				Services: []Service{
					{Name: "service1", URL: "custom://example.com", Env: "prod", Healthy: true},
				},
			},
			wantValid: false,
			wantMsg:   "invalid service URL scheme for service: service1 -> custom://example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValid, gotMsg := tt.config.isValid()
			if gotValid != tt.wantValid {
				t.Errorf("isValid() gotValid = %v, want %v", gotValid, tt.wantValid)
			}
			if !tt.wantValid && gotMsg != tt.wantMsg {
				t.Errorf("isValid() gotMsg = %v, want %v", gotMsg, tt.wantMsg)
			}
		})
	}
}

func TestService_JSONUnmarshal(t *testing.T) {
	jsonData := `{
		"services": [
			{
				"name": "test-service",
				"url": "https://example.com",
				"env": "prod",
				"healthy": true
			}
		]
	}`

	var config Configuration
	err := json.Unmarshal([]byte(jsonData), &config)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if len(config.Services) != 1 {
		t.Fatalf("Expected 1 service, got %d", len(config.Services))
	}

	service := config.Services[0]
	if service.Name != "test-service" {
		t.Errorf("Expected name 'test-service', got '%s'", service.Name)
	}
	if service.URL != "https://example.com" {
		t.Errorf("Expected URL 'https://example.com', got '%s'", service.URL)
	}
	if service.Env != "prod" {
		t.Errorf("Expected env 'prod', got '%s'", service.Env)
	}
	if !service.Healthy {
		t.Errorf("Expected healthy true, got false")
	}
}
