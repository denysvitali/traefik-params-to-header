// Package traefik_params_to_header converts query parameters to request headers.
package traefik_params_to_header

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// Config holds the plugin configuration.
type Config struct {
	// ParamToHeader maps query parameter names to header names.
	// Example: {"token": "X-Api-Token", "v": "Api-Version"}
	ParamToHeader map[string]string `json:"paramToHeader,omitempty"`

	// RemoveParams controls whether converted parameters are removed from the URL.
	// This is useful for security when converting tokens to headers.
	RemoveParams bool `json:"removeParams,omitempty"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		ParamToHeader: make(map[string]string),
		RemoveParams:  false,
	}
}

// ParamsToHeader is the plugin that converts query parameters to headers.
type ParamsToHeader struct {
	next          http.Handler
	paramToHeader map[string]string
	removeParams  bool
	name          string
}

// New creates a new ParamsToHeader plugin instance.
func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	if len(config.ParamToHeader) == 0 {
		return nil, fmt.Errorf("paramToHeader cannot be empty")
	}

	return &ParamsToHeader{
		next:          next,
		paramToHeader: config.ParamToHeader,
		removeParams:  config.RemoveParams,
		name:          name,
	}, nil
}

func (p *ParamsToHeader) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	// Parse query parameters
	queryParams := req.URL.Query()

	// Convert parameters to headers
	for paramName, headerName := range p.paramToHeader {
		if paramValue := queryParams.Get(paramName); paramValue != "" {
			req.Header.Set(headerName, paramValue)
		}
	}

	// Remove parameters from URL if requested
	if p.removeParams && len(p.paramToHeader) > 0 {
		newQuery := url.Values{}
		for key, values := range queryParams {
			// Keep parameter if it's not in the conversion map
			if _, shouldRemove := p.paramToHeader[key]; !shouldRemove {
				newQuery[key] = values
			}
		}

		// Update the request URL with filtered query parameters
		req.URL.RawQuery = newQuery.Encode()
	}

	p.next.ServeHTTP(rw, req)
}
