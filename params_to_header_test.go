package traefik_params_to_header_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	paramstoheader "github.com/denysvitali/traefik-params-to-header"
)

func TestParamsToHeader_BasicConversion(t *testing.T) {
	cfg := paramstoheader.CreateConfig()
	cfg.ParamToHeader = map[string]string{
		"token": "X-Api-Token",
		"v":     "Api-Version",
	}

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})

	handler, err := paramstoheader.New(ctx, next, cfg, "params-to-header-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/api?token=FOO&v=0.0.1", nil)
	if err != nil {
		t.Fatal(err)
	}

	handler.ServeHTTP(recorder, req)

	assertHeader(t, req, "X-Api-Token", "FOO")
	assertHeader(t, req, "Api-Version", "0.0.1")
}

func TestParamsToHeader_MissingParams(t *testing.T) {
	cfg := paramstoheader.CreateConfig()
	cfg.ParamToHeader = map[string]string{
		"token": "X-Api-Token",
		"v":     "Api-Version",
	}

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})

	handler, err := paramstoheader.New(ctx, next, cfg, "params-to-header-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	// Request with only one of the configured parameters
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/api?token=FOO", nil)
	if err != nil {
		t.Fatal(err)
	}

	handler.ServeHTTP(recorder, req)

	assertHeader(t, req, "X-Api-Token", "FOO")
	// v parameter is missing, so Api-Version header should not be set
	if req.Header.Get("Api-Version") != "" {
		t.Errorf("Api-Version header should not be set when parameter is missing")
	}
}

func TestParamsToHeader_RemoveParams(t *testing.T) {
	cfg := paramstoheader.CreateConfig()
	cfg.ParamToHeader = map[string]string{
		"token": "X-Api-Token",
	}
	cfg.RemoveParams = true

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})

	handler, err := paramstoheader.New(ctx, next, cfg, "params-to-header-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/api?token=SECRET&other=value", nil)
	if err != nil {
		t.Fatal(err)
	}

	handler.ServeHTTP(recorder, req)

	assertHeader(t, req, "X-Api-Token", "SECRET")

	// token parameter should be removed from URL
	if req.URL.Query().Get("token") != "" {
		t.Errorf("token parameter should be removed from URL")
	}

	// other parameter should still be present
	if req.URL.Query().Get("other") != "value" {
		t.Errorf("other parameter should remain in URL, got: %s", req.URL.Query().Get("other"))
	}
}

func TestParamsToHeader_KeepParams(t *testing.T) {
	cfg := paramstoheader.CreateConfig()
	cfg.ParamToHeader = map[string]string{
		"token": "X-Api-Token",
	}
	cfg.RemoveParams = false

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})

	handler, err := paramstoheader.New(ctx, next, cfg, "params-to-header-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/api?token=SECRET", nil)
	if err != nil {
		t.Fatal(err)
	}

	handler.ServeHTTP(recorder, req)

	assertHeader(t, req, "X-Api-Token", "SECRET")

	// token parameter should still be present in URL
	if req.URL.Query().Get("token") != "SECRET" {
		t.Errorf("token parameter should remain in URL when RemoveParams is false")
	}
}

func TestParamsToHeader_EmptyConfig(t *testing.T) {
	cfg := paramstoheader.CreateConfig()
	// Empty ParamToHeader map

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})

	_, err := paramstoheader.New(ctx, next, cfg, "params-to-header-plugin")
	if err == nil {
		t.Fatal("expected error for empty ParamToHeader config")
	}
}

func TestParamsToHeader_HeaderOverwrite(t *testing.T) {
	cfg := paramstoheader.CreateConfig()
	cfg.ParamToHeader = map[string]string{
		"token": "X-Api-Token",
	}

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})

	handler, err := paramstoheader.New(ctx, next, cfg, "params-to-header-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/api?token=NEW", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Set an existing header
	req.Header.Set("X-Api-Token", "OLD")

	handler.ServeHTTP(recorder, req)

	// Header should be overwritten with the parameter value
	assertHeader(t, req, "X-Api-Token", "NEW")
}

func TestParamsToHeader_NoParamsInURL(t *testing.T) {
	cfg := paramstoheader.CreateConfig()
	cfg.ParamToHeader = map[string]string{
		"token": "X-Api-Token",
	}

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})

	handler, err := paramstoheader.New(ctx, next, cfg, "params-to-header-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/api", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Set an existing header
	req.Header.Set("X-Api-Token", "EXISTING")

	handler.ServeHTTP(recorder, req)

	// Header should remain unchanged when parameter doesn't exist
	assertHeader(t, req, "X-Api-Token", "EXISTING")
}

func TestParamsToHeader_MultipleValues(t *testing.T) {
	cfg := paramstoheader.CreateConfig()
	cfg.ParamToHeader = map[string]string{
		"id": "X-Request-ID",
	}

	ctx := context.Background()
	next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {})

	handler, err := paramstoheader.New(ctx, next, cfg, "params-to-header-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	// URL with multiple values for the same parameter
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/api?id=first&id=second", nil)
	if err != nil {
		t.Fatal(err)
	}

	handler.ServeHTTP(recorder, req)

	// Should use the first value (per url.Values.Get() behavior)
	assertHeader(t, req, "X-Request-ID", "first")
}

func assertHeader(t *testing.T, req *http.Request, key, expected string) {
	t.Helper()

	actual := req.Header.Get(key)
	if actual != expected {
		t.Errorf("header %s: expected %q, got %q", key, expected, actual)
	}
}
