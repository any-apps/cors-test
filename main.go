package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	var url string
	var headers flagArray
	var method string
	var verbose bool
	var quiet bool
	var outputFormat string

	flag.StringVar(&url, "url", "", "URL to test for CORS (required)")
	flag.Var(&headers, "header", "Custom headers to send with the request (can be used multiple times)")
	flag.StringVar(&method, "method", "GET", "HTTP method to use")
	flag.BoolVar(&verbose, "verbose", false, "Show detailed output")
	flag.BoolVar(&quiet, "quiet", false, "Suppress non-essential output")
	flag.StringVar(&outputFormat, "output", "text", "Output format: text, json")
	flag.Parse()

	// Check if URL is provided
	if url == "" {
		log.Fatal("URL is required. Use -url flag to specify the URL to test.")
	}

	// Validate output format
	if outputFormat != "text" && outputFormat != "json" {
		log.Fatal("Output format must be either 'text' or 'json'")
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Create request
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
	}

	// Add custom headers
	for _, header := range headers {
		parts := strings.SplitN(header, ":", 2)
		if len(parts) != 2 {
			log.Fatalf("Invalid header format: %s. Use 'Key: Value' format", header)
		}
		req.Header.Set(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
	}

	// Set common headers for CORS testing
	req.Header.Set("Origin", "https://example.com")

	if verbose && !quiet {
		fmt.Printf("Testing CORS for: %s\n", url)
		fmt.Printf("Method: %s\n", method)
		if len(headers) > 0 {
			fmt.Println("Custom headers:")
			for _, header := range headers {
				fmt.Printf("  %s\n", header)
			}
		}
	}

	// Make the request
	resp, err := client.Do(req)
	if err != nil {
		if quiet {
			os.Exit(3) // Network error
		}
		log.Fatalf("Error making request: %v", err)
	}
	defer resp.Body.Close()

	// Analyze CORS headers and get exit code
	exitCode := analyzeCORSHeaders(resp, verbose, quiet, outputFormat)
	os.Exit(exitCode)
}

type flagArray []string

func (f *flagArray) String() string {
	return strings.Join(*f, ", ")
}

func (f *flagArray) Set(value string) error {
	*f = append(*f, value)
	return nil
}

type CORSResult struct {
	StatusCode           int                    `json:"status_code"`
	CORSEnabled          bool                   `json:"cors_enabled"`
	AllowOrigin          string                 `json:"allow_origin"`
	AllowMethods         string                 `json:"allow_methods"`
	AllowHeaders         string                 `json:"allow_headers"`
	AllowCredentials     string                 `json:"allow_credentials"`
	MaxAge               string                 `json:"max_age"`
	ExposeHeaders        string                 `json:"expose_headers"`
	AllHeaders           map[string]string      `json:"all_headers,omitempty"`
	Warnings             []string               `json:"warnings,omitempty"`
	ErrorMessage         string                 `json:"error_message,omitempty"`
	URL                  string                 `json:"url"`
	Method               string                 `json:"method"`
	HTTPError            bool                   `json:"http_error"`
}

func analyzeCORSHeaders(resp *http.Response, verbose, quiet bool, outputFormat string) int {
	var exitCode int

	corsHeaders := map[string]string{
		"Access-Control-Allow-Origin":      resp.Header.Get("Access-Control-Allow-Origin"),
		"Access-Control-Allow-Methods":     resp.Header.Get("Access-Control-Allow-Methods"),
		"Access-Control-Allow-Headers":     resp.Header.Get("Access-Control-Allow-Headers"),
		"Access-Control-Allow-Credentials": resp.Header.Get("Access-Control-Allow-Credentials"),
		"Access-Control-Max-Age":           resp.Header.Get("Access-Control-Max-Age"),
		"Access-Control-Expose-Headers":    resp.Header.Get("Access-Control-Expose-Headers"),
	}

	// Check if CORS is enabled
	allowOrigin := corsHeaders["Access-Control-Allow-Origin"]
	
	// Create result struct
	result := CORSResult{
		StatusCode:       resp.StatusCode,
		CORSEnabled:      allowOrigin != "",
		AllowOrigin:      allowOrigin,
		AllowMethods:     corsHeaders["Access-Control-Allow-Methods"],
		AllowHeaders:     corsHeaders["Access-Control-Allow-Headers"],
		AllowCredentials: corsHeaders["Access-Control-Allow-Credentials"],
		MaxAge:           corsHeaders["Access-Control-Max-Age"],
		ExposeHeaders:    corsHeaders["Access-Control-Expose-Headers"],
		URL:              resp.Request.URL.String(),
		Method:           resp.Request.Method,
		HTTPError:        resp.StatusCode >= 400,
		Warnings:         []string{},
	}

	// Check if CORS is enabled
	if allowOrigin == "" {
		// CORS not enabled
		exitCode = 1
		result.ErrorMessage = "CORS not enabled (no Access-Control-Allow-Origin header)"
	} else {
		// CORS is enabled
		exitCode = 0

		// Check for wildcard origin (warning but not error)
		if allowOrigin == "*" && !quiet {
			result.Warnings = append(result.Warnings, "Allows all origins (not recommended for production)")
		}
	}

	// Check for HTTP errors
	if resp.StatusCode >= 400 {
		exitCode = 2
	}

	// Add all headers in verbose mode
	if verbose {
		allHeaders := make(map[string]string)
		for name, values := range resp.Header {
			allHeaders[name] = strings.Join(values, ", ")
		}
		result.AllHeaders = allHeaders
	}

	// Output based on format
	switch outputFormat {
	case "json":
		jsonOutput, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			log.Fatalf("Error marshaling JSON output: %v", err)
		}
		fmt.Println(string(jsonOutput))
	default: // text format
		if !quiet {
			fmt.Printf("\n=== CORS Test Results ===\n")
			fmt.Printf("Status Code: %d\n", resp.StatusCode)
			
			if result.ErrorMessage != "" {
				fmt.Printf("❌ CORS: %s\n", result.ErrorMessage)
			} else {
				fmt.Printf("✅ CORS: Enabled\n")
				fmt.Printf("   Allowed Origins: %s\n", allowOrigin)

				// Show warnings
				for _, warning := range result.Warnings {
					fmt.Printf("   ⚠️  Warning: %s\n", warning)
				}

				// Show allowed methods
				allowMethods := corsHeaders["Access-Control-Allow-Methods"]
				if allowMethods != "" {
					fmt.Printf("   Allowed Methods: %s\n", allowMethods)
				}

				// Show allowed headers
				allowHeaders := corsHeaders["Access-Control-Allow-Headers"]
				if allowHeaders != "" {
					fmt.Printf("   Allowed Headers: %s\n", allowHeaders)
				}

				// Check credentials
				allowCredentials := corsHeaders["Access-Control-Allow-Credentials"]
				if allowCredentials == "true" {
					fmt.Printf("   Credentials: Allowed\n")
				} else {
					fmt.Printf("   Credentials: Not allowed\n")
				}

				// Show max age
				maxAge := corsHeaders["Access-Control-Max-Age"]
				if maxAge != "" {
					fmt.Printf("   Max Age: %s seconds\n", maxAge)
				}

				// Show exposed headers
				exposeHeaders := corsHeaders["Access-Control-Expose-Headers"]
				if exposeHeaders != "" {
					fmt.Printf("   Exposed Headers: %s\n", exposeHeaders)
				}
			}
		}

		// Show all headers in verbose mode
		if verbose && !quiet && outputFormat == "text" {
			fmt.Println("\n=== All Response Headers ===")
			for name, values := range resp.Header {
				fmt.Printf("%s: %s\n", name, strings.Join(values, ", "))
			}
		}
	}

	return exitCode
}