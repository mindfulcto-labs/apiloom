package importer

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// kongConfig represents a Kong declarative configuration file.
type kongConfig struct {
	FormatVersion string        `yaml:"_format_version"`
	Services      []kongService `yaml:"services"`
}

// kongService represents a Kong service entry.
type kongService struct {
	Name     string        `yaml:"name"`
	Host     string        `yaml:"host"`
	Port     int           `yaml:"port"`
	Protocol string        `yaml:"protocol"`
	Routes   []kongRoute   `yaml:"routes"`
	Plugins  []kongPlugin  `yaml:"plugins"`
}

// kongRoute represents a Kong route entry.
type kongRoute struct {
	Name    string   `yaml:"name"`
	Paths   []string `yaml:"paths"`
	Methods []string `yaml:"methods"`
}

// kongPlugin represents a Kong plugin entry.
type kongPlugin struct {
	Name string `yaml:"name"`
}

// ParseKong parses a Kong declarative YAML config file and returns routes and backends.
// Supports format versions "2.1" and "3.0". Returns an error if _format_version is missing.
func ParseKong(filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("reading kong config: %w", err)
	}

	var cfg kongConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing kong config: %w", err)
	}

	if cfg.FormatVersion == "" {
		return nil, fmt.Errorf("invalid Kong config: _format_version is required")
	}

	result := &ImportResult{}
	seenBackends := make(map[string]bool)

	for _, svc := range cfg.Services {
		// Build backend URL from service fields.
		protocol := svc.Protocol
		if protocol == "" {
			protocol = "http"
		}
		port := svc.Port
		if port == 0 {
			if protocol == "https" {
				port = 443
			} else {
				port = 80
			}
		}

		backendURL := fmt.Sprintf("%s://%s:%d", protocol, svc.Host, port)

		// Deduplicate backends by service name.
		if !seenBackends[svc.Name] {
			bCfg, marshalErr := json.Marshal(backendCfg{
				URL:            backendURL,
				ConnectTimeout: "5s",
				ReadTimeout:    "30s",
			})
			if marshalErr != nil {
				return nil, fmt.Errorf("marshaling backend config: %w", marshalErr)
			}
			result.Backends = append(result.Backends, BackendSpec{
				Name:   svc.Name,
				Config: bCfg,
			})
			seenBackends[svc.Name] = true
		}

		// Plugin warnings at service level.
		for _, p := range svc.Plugins {
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("Service %q has plugin %q — configure equivalent FlexGateway block",
					svc.Name, p.Name))
		}

		// Routes.
		for _, route := range svc.Routes {
			endpoint := "/"
			if len(route.Paths) > 0 {
				endpoint = route.Paths[0]
			}

			method := "GET"
			if len(route.Methods) > 0 {
				method = strings.ToUpper(route.Methods[0])
			}

			routeName := route.Name
			if routeName == "" {
				routeName = sanitizeName(svc.Name + "-" + endpoint)
			}

			rCfg, marshalErr := json.Marshal(routeConfig{
				Endpoint: endpoint,
				Method:   method,
				Backend: []backendRef{
					{Host: []string{backendURL}, URLPattern: endpoint},
				},
				InputQueryStrings: []string{"*"},
				InputHeaders:      []string{"*"},
			})
			if marshalErr != nil {
				return nil, fmt.Errorf("marshaling route config: %w", marshalErr)
			}

			meta, marshalErr := json.Marshal(routeMetadata{
				SourceFile: "kong",
			})
			if marshalErr != nil {
				return nil, fmt.Errorf("marshaling route metadata: %w", marshalErr)
			}

			result.Routes = append(result.Routes, RouteSpec{
				Name:     routeName,
				Config:   rCfg,
				Metadata: meta,
			})
		}
	}

	return result, nil
}
