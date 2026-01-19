package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateServer(t *testing.T) {
	tests := []struct {
		name             string
		config           *Configuration
		wantServiceCount int
		wantServiceNames []string
	}{
		{
			name: "creates server with multiple services",
			config: &Configuration{
				Services: []Service{
					{Name: "service1", URL: "https://example.com", Env: "prod", Healthy: true},
					{Name: "service2", URL: "https://test.com", Env: "dev", Healthy: false},
					{Name: "service3", URL: "https://prod.com", Env: "prod", Healthy: true},
				},
			},
			wantServiceCount: 3,
			wantServiceNames: []string{"service1", "service2", "service3"},
		},
		{
			name: "creates server with empty services",
			config: &Configuration{
				Services: []Service{},
			},
			wantServiceCount: 0,
			wantServiceNames: []string{},
		},
		{
			name: "creates server with single service",
			config: &Configuration{
				Services: []Service{
					{Name: "single-service", URL: "https://example.com", Env: "prod", Healthy: true},
				},
			},
			wantServiceCount: 1,
			wantServiceNames: []string{"single-service"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := createServer(tt.config)

			if server == nil {
				t.Fatal("createServer() returned nil")
			}

			if len(server.serviceMap) != tt.wantServiceCount {
				t.Errorf("createServer() serviceMap length = %d, want %d", len(server.serviceMap), tt.wantServiceCount)
			}

			// Verify all expected services are in the map
			for _, wantName := range tt.wantServiceNames {
				service, ok := server.serviceMap[wantName]
				if !ok {
					t.Errorf("createServer() serviceMap missing service: %s", wantName)
					continue
				}

				if service.Name != wantName {
					t.Errorf("createServer() serviceMap[%s].Name = %s, want %s", wantName, service.Name, wantName)
				}
			}

			// Verify serviceMap contains correct service data
			for name, service := range server.serviceMap {
				// Find the original service in config
				var found bool
				for _, origService := range tt.config.Services {
					if origService.Name == name {
						found = true
						if service.Name != origService.Name {
							t.Errorf("createServer() serviceMap[%s].Name = %s, want %s", name, service.Name, origService.Name)
						}
						if service.URL != origService.URL {
							t.Errorf("createServer() serviceMap[%s].URL = %s, want %s", name, service.URL, origService.URL)
						}
						if service.Env != origService.Env {
							t.Errorf("createServer() serviceMap[%s].Env = %s, want %s", name, service.Env, origService.Env)
						}
						if service.Healthy != origService.Healthy {
							t.Errorf("createServer() serviceMap[%s].Healthy = %v, want %v", name, service.Healthy, origService.Healthy)
						}
						break
					}
				}
				if !found {
					t.Errorf("createServer() serviceMap contains unexpected service: %s", name)
				}
			}
		})
	}
}

func TestServer_HandleServices(t *testing.T) {
	config := &Configuration{
		Services: []Service{
			{Name: "service1", URL: "https://example.com", Env: "prod", Healthy: true},
			{Name: "service2", URL: "https://test.com", Env: "dev", Healthy: false},
			{Name: "service3", URL: "https://prod.com", Env: "prod", Healthy: false},
		},
	}
	server := createServer(config)

	tests := []struct {
		name             string
		method           string
		queryParams      string
		wantStatus       int
		wantServices     int
		wantServiceNames []string
	}{
		{
			name:         "GET all services",
			method:       http.MethodGet,
			queryParams:  "",
			wantStatus:   http.StatusOK,
			wantServices: 3,
		},
		{
			name:             "GET services filtered by env=prod",
			method:           http.MethodGet,
			queryParams:      "?env=prod",
			wantStatus:       http.StatusOK,
			wantServices:     2,
			wantServiceNames: []string{"service1", "service3"},
		},
		{
			name:             "GET services filtered by env=dev",
			method:           http.MethodGet,
			queryParams:      "?env=dev",
			wantStatus:       http.StatusOK,
			wantServices:     1,
			wantServiceNames: []string{"service2"},
		},
		{
			name:             "GET services filtered by healthy=true",
			method:           http.MethodGet,
			queryParams:      "?healthy=true",
			wantStatus:       http.StatusOK,
			wantServices:     1,
			wantServiceNames: []string{"service1"},
		},
		{
			name:             "GET services filtered by healthy=false",
			method:           http.MethodGet,
			queryParams:      "?healthy=false",
			wantStatus:       http.StatusOK,
			wantServices:     2,
			wantServiceNames: []string{"service2", "service3"},
		},
		{
			name:             "GET services filtered by env=prod and healthy=true",
			method:           http.MethodGet,
			queryParams:      "?env=prod&healthy=true",
			wantStatus:       http.StatusOK,
			wantServices:     1,
			wantServiceNames: []string{"service1"},
		},
		{
			name:             "GET services filtered by env=prod and healthy=false",
			method:           http.MethodGet,
			queryParams:      "?env=prod&healthy=false",
			wantStatus:       http.StatusOK,
			wantServices:     1,
			wantServiceNames: []string{"service3"},
		},
		{
			name:         "POST method not allowed",
			method:       http.MethodPost,
			queryParams:  "",
			wantStatus:   http.StatusMethodNotAllowed,
			wantServices: 0,
		},
		{
			name:         "PUT method not allowed",
			method:       http.MethodPut,
			queryParams:  "",
			wantStatus:   http.StatusMethodNotAllowed,
			wantServices: 0,
		},
		{
			name:         "invalid healthy parameter returns 400",
			method:       http.MethodGet,
			queryParams:  "?healthy=invalid",
			wantStatus:   http.StatusBadRequest,
			wantServices: 0,
		},
		{
			name:         "empty env parameter returns all",
			method:       http.MethodGet,
			queryParams:  "?env=",
			wantStatus:   http.StatusOK,
			wantServices: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/services"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			server.handleServices(w, req)

			resp := w.Result()
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("handleServices() status = %v, want %v", resp.StatusCode, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK {
				var services []Service
				if err := json.NewDecoder(resp.Body).Decode(&services); err != nil {
					t.Errorf("handleServices() failed to decode response: %v", err)
					return
				}

				if len(services) != tt.wantServices {
					t.Errorf("handleServices() returned %d services, want %d", len(services), tt.wantServices)
				}

				if tt.wantServiceNames != nil {
					serviceNames := make(map[string]bool)
					for _, s := range services {
						serviceNames[s.Name] = true
					}
					for _, wantName := range tt.wantServiceNames {
						if !serviceNames[wantName] {
							t.Errorf("handleServices() missing expected service: %s", wantName)
						}
					}
				}

				contentType := resp.Header.Get("Content-Type")
				if contentType != "application/json" {
					t.Errorf("handleServices() Content-Type = %v, want application/json", contentType)
				}
			}
		})
	}
}

func TestServer_HandleServiceByName(t *testing.T) {
	config := &Configuration{
		Services: []Service{
			{Name: "service1", URL: "https://example.com", Env: "prod", Healthy: true},
			{Name: "service2", URL: "https://test.com", Env: "dev", Healthy: false},
		},
	}
	server := createServer(config)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantName   string
	}{
		{
			name:       "GET existing service",
			method:     http.MethodGet,
			path:       "/services/service1",
			wantStatus: http.StatusOK,
			wantName:   "service1",
		},
		{
			name:       "GET another existing service",
			method:     http.MethodGet,
			path:       "/services/service2",
			wantStatus: http.StatusOK,
			wantName:   "service2",
		},
		{
			name:       "GET non-existent service",
			method:     http.MethodGet,
			path:       "/services/nonexistent",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "GET service with empty name",
			method:     http.MethodGet,
			path:       "/services/",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "POST method not allowed",
			method:     http.MethodPost,
			path:       "/services/service1",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "PUT method not allowed",
			method:     http.MethodPut,
			path:       "/services/service1",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "DELETE method not allowed",
			method:     http.MethodDelete,
			path:       "/services/service1",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()

			server.handleServiceByName(w, req)

			resp := w.Result()
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("handleServiceByName() status = %v, want %v", resp.StatusCode, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK {
				var service Service
				if err := json.NewDecoder(resp.Body).Decode(&service); err != nil {
					t.Errorf("handleServiceByName() failed to decode response: %v", err)
					return
				}

				if service.Name != tt.wantName {
					t.Errorf("handleServiceByName() service name = %v, want %v", service.Name, tt.wantName)
				}

				contentType := resp.Header.Get("Content-Type")
				if contentType != "application/json" {
					t.Errorf("handleServiceByName() Content-Type = %v, want application/json", contentType)
				}
			}
		})
	}
}
