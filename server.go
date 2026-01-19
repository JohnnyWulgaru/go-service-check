package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	serviceMap map[string]Service
}

func createServer(config *Configuration) *Server {
	serviceMap := make(map[string]Service)
	for i := range config.Services {
		serviceMap[config.Services[i].Name] = config.Services[i]
	}
	return &Server{
		serviceMap: serviceMap,
	}
}

func (s *Server) handleServices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	env := r.URL.Query().Get("env")
	healthyStr := r.URL.Query().Get("healthy")
	var healthy *bool = nil

	if healthyStr != "" {
		h, err := strconv.ParseBool(healthyStr)
		if err != nil {
			http.Error(w, "Invalid healthy parameter", http.StatusBadRequest)
			return
		}
		healthy = &h
	}
	filtered := make([]Service, 0)
	for _, service := range s.serviceMap {
		if env != "" && service.Env != env {
			continue
		}
		if healthy != nil && service.Healthy != *healthy {
			continue
		}

		filtered = append(filtered, service)
	}

	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(filtered)
	if err != nil {
		log.Printf("Failed to encode response: %v\n", err)
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleServiceByName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// this is a bit shakey. A proper router would be better :)
	name := strings.TrimPrefix(r.URL.Path, "/services/")
	if name == "" {
		http.Error(w, "Service name is required", http.StatusBadRequest)
		return
	}

	service, ok := s.serviceMap[name]
	if ok {
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(service)
		if err != nil {
			log.Printf("Failed to encode response: %v\n", err)
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
			return
		}
	} else {
		http.Error(w, "Service not found", http.StatusNotFound)
		return
	}
}
