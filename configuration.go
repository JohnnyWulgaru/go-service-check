package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
)

type Configuration struct {
	Services []Service `json:"services"`
}

type Service struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Env     string `json:"env"`
	Healthy bool   `json:"healthy"`
}

func loadConfiguration(configFile string) (*Configuration, error) {
	if configFile == "" {
		return nil, fmt.Errorf("configuration file path is empty")
	}

	// load configuration from a file
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read configuration file: %w", err)
	}

	// unmarshal data
	var config Configuration
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal configuration file: %w", err)
	}

	// validate configuration
	if isValid, message := config.isValid(); !isValid {
		return nil, fmt.Errorf("invalid configuration: %s", message)
	}

	return &config, nil
}

func (c Configuration) isValid() (bool, string) {
	seen := make(map[string]bool)
	for _, service := range c.Services {
		if service.Name == "" {
			return false, "service name is empty"
		}

		// check for unique names
		if seen[service.Name] {
			return false, fmt.Sprintf("duplicate service name: %s", service.Name)
		}
		seen[service.Name] = true

		// check if URL is set
		if service.URL == "" {
			return false, fmt.Sprintf("service URL is empty for service: %s", service.Name)
		}

		// try to parse the URL
		parsedUrl, err := url.Parse(service.URL)
		if err != nil || parsedUrl.Scheme == "" || parsedUrl.Host == "" {
			return false, fmt.Sprintf("invalid service URL for service: %s -> %s", service.Name, service.URL)
		}
		if parsedUrl.Scheme != "http" && parsedUrl.Scheme != "https" {
			return false, fmt.Sprintf("invalid service URL scheme for service: %s -> %s", service.Name, service.URL)
		}

		// check that env is set
		if service.Env == "" {
			return false, fmt.Sprintf("service env is empty for service: %s", service.Name)
		}
	}

	return true, ""
}
