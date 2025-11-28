package main

import (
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
	
	// Test that the array contains the expected values
	if len(fa) != 2 {
		t.Errorf("Expected length 2, got %d", len(fa))
	}
	
	if fa[0] != "header1: value1" {
		t.Errorf("Expected first element to be 'header1: value1', got %s", fa[0])
	}
	
	if fa[1] != "header2: value2" {
		t.Errorf("Expected second element to be 'header2: value2', got %s", fa[1])
	}
}

func TestCORSResultStruct(t *testing.T) {
	// Test the CORSResult struct and related functionality
	result := CORSResult{
		StatusCode:      200,
		CORSEnabled:     true,
		AllowOrigin:     "https://example.com",
		AllowMethods:    "GET, POST",
		AllowHeaders:    "Content-Type",
		AllowCredentials: "true",
		URL:            "https://example.com/test",
		Method:         "GET",
		HTTPError:      false,
		Warnings:       []string{"Test warning"},
	}

	if result.StatusCode != 200 {
		t.Errorf("Expected status code 200, got %d", result.StatusCode)
	}

	if !result.CORSEnabled {
		t.Errorf("Expected CORS to be enabled")
	}

	if result.AllowOrigin != "https://example.com" {
		t.Errorf("Expected AllowOrigin 'https://example.com', got %s", result.AllowOrigin)
	}

	if len(result.Warnings) != 1 {
		t.Errorf("Expected 1 warning, got %d", len(result.Warnings))
	}

	if result.Warnings[0] != "Test warning" {
		t.Errorf("Expected warning 'Test warning', got %s", result.Warnings[0])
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