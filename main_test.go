package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFlagArray(t *testing.T) {
	var fa flagArray
	
	// Test Set method
	err := fa.Set("header1: value1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	err = fa.Set("header2: value2")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Test String method
	expected := "header1: value1, header2: value2"
	actual := fa.String()
	if actual != expected {
		t.Errorf("Expected %s, got %s", expected, actual)
	}
}

func TestAnalyzeCORSHeaders(t *testing.T) {
	tests := []struct {
		name           string
		setupResponse  func() *http.Response
		verbose        bool
		quiet          bool
		outputFormat   string
		expectedExitCode int
	}{
		{
			name: "CORS enabled with wildcard",
			setupResponse: func() *http.Response {
				req, _ := http.NewRequest("GET", "https://example.com/test", nil)
				rec := httptest.NewRecorder()
				rec.Header().Set("Access-Control-Allow-Origin", "*")
				rec.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT")
				rec.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				rec.Header().Set("Access-Control-Allow-Credentials", "true")
				rec.Header().Set("Access-Control-Max-Age", "86400")
				rec.Header().Set("Access-Control-Expose-Headers", "X-Custom-Header")
				resp := rec.Result()
				resp.Request = req // Set the request field
				return resp
			},
			verbose:        false,
			quiet:          false,
			outputFormat:   "text",
			expectedExitCode: 0,
		},
		{
			name: "CORS not enabled",
			setupResponse: func() *http.Response {
				req, _ := http.NewRequest("GET", "https://example.com/test", nil)
				rec := httptest.NewRecorder()
				// No CORS headers
				resp := rec.Result()
				resp.Request = req // Set the request field
				return resp
			},
			verbose:        false,
			quiet:          false,
			outputFormat:   "text",
			expectedExitCode: 1,
		},
		{
			name: "HTTP error status",
			setupResponse: func() *http.Response {
				req, _ := http.NewRequest("GET", "https://example.com/test", nil)
				rec := httptest.NewRecorder()
				rec.WriteHeader(http.StatusBadRequest) // 400
				rec.Header().Set("Access-Control-Allow-Origin", "*")
				resp := rec.Result()
				resp.Request = req // Set the request field
				return resp
			},
			verbose:        false,
			quiet:          false,
			outputFormat:   "text",
			expectedExitCode: 2,
		},
		{
			name: "CORS enabled with specific origin",
			setupResponse: func() *http.Response {
				req, _ := http.NewRequest("GET", "https://example.com/test", nil)
				rec := httptest.NewRecorder()
				rec.Header().Set("Access-Control-Allow-Origin", "https://example.com")
				resp := rec.Result()
				resp.Request = req // Set the request field
				return resp
			},
			verbose:        false,
			quiet:          false,
			outputFormat:   "text",
			expectedExitCode: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := tt.setupResponse()
			defer resp.Body.Close()
			
			exitCode := analyzeCORSHeaders(resp, tt.verbose, tt.quiet, tt.outputFormat)
			
			if exitCode != tt.expectedExitCode {
				t.Errorf("Expected exit code %d, got %d", tt.expectedExitCode, exitCode)
			}
		})
	}
}

func TestParseHeader(t *testing.T) {
	// Test the header parsing logic from the main function
	headers := []string{"Authorization: Bearer token123", "Content-Type: application/json"}
	
	for _, header := range headers {
		parts := strings.SplitN(header, ":", 2)
		if len(parts) != 2 {
			t.Errorf("Invalid header format: %s", header)
		}
		
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		
		if key == "" || value == "" {
			t.Errorf("Empty key or value in header: %s", header)
		}
	}
}