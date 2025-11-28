package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkAnalyzeCORSHeaders(b *testing.B) {
	req, _ := http.NewRequest("GET", "https://example.com/test", nil)
	rec := httptest.NewRecorder()
	rec.Header().Set("Access-Control-Allow-Origin", "*")
	rec.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
	rec.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	rec.Header().Set("Access-Control-Allow-Credentials", "true")
	rec.Header().Set("Access-Control-Max-Age", "86400")
	rec.Header().Set("Access-Control-Expose-Headers", "X-Custom-Header")
	resp := rec.Result()
	resp.Request = req // Set the request field
	defer resp.Body.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		analyzeCORSHeaders(resp, false, false, "text")
	}
}

func BenchmarkAnalyzeCORSHeadersVerbose(b *testing.B) {
	req, _ := http.NewRequest("GET", "https://example.com/test", nil)
	rec := httptest.NewRecorder()
	rec.Header().Set("Access-Control-Allow-Origin", "*")
	rec.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
	rec.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	rec.Header().Set("Access-Control-Allow-Credentials", "true")
	rec.Header().Set("Access-Control-Max-Age", "86400")
	rec.Header().Set("Access-Control-Expose-Headers", "X-Custom-Header")
	resp := rec.Result()
	resp.Request = req // Set the request field
	defer resp.Body.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		analyzeCORSHeaders(resp, true, false, "text")
	}
}

func BenchmarkAnalyzeCORSHeadersNoCORS(b *testing.B) {
	req, _ := http.NewRequest("GET", "https://example.com/test", nil)
	rec := httptest.NewRecorder()
	// No CORS headers
	resp := rec.Result()
	resp.Request = req // Set the request field
	defer resp.Body.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		analyzeCORSHeaders(resp, false, false, "text")
	}
}

func BenchmarkRequestCreation(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := http.NewRequest("GET", "https://example.com/test", nil)
		if err != nil {
			b.Fatal(err)
		}
	}
}