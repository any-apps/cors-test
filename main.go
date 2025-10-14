package main

import (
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

	flag.StringVar(&url, "url", "", "URL to test for CORS (required)")
	flag.Var(&headers, "header", "Custom headers to send with the request (can be used multiple times)")
	flag.StringVar(&method, "method", "GET", "HTTP method to use")
	flag.BoolVar(&verbose, "verbose", false, "Show detailed output")
	flag.BoolVar(&quiet, "quiet", false, "Suppress non-essential output")
	flag.Parse()

	// Check if URL is provided
	if url == "" {
		log.Fatal("URL is required. Use -url flag to specify the URL to test.")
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
	exitCode := analyzeCORSHeaders(resp, verbose, quiet)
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

func analyzeCORSHeaders(resp *http.Response, verbose, quiet bool) int {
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
	if allowOrigin == "" {
		// CORS not enabled
		exitCode = 1
		if !quiet {
			fmt.Printf("\n=== CORS Test Results ===\n")
			fmt.Printf("Status Code: %d\n", resp.StatusCode)
			fmt.Println("❌ CORS: Not enabled (no Access-Control-Allow-Origin header)")
		}
	} else {
		// CORS is enabled
		exitCode = 0
		if !quiet {
			fmt.Printf("\n=== CORS Test Results ===\n")
			fmt.Printf("Status Code: %d\n", resp.StatusCode)
			fmt.Printf("✅ CORS: Enabled\n")
			fmt.Printf("   Allowed Origins: %s\n", allowOrigin)

			if allowOrigin == "*" {
				fmt.Printf("   ⚠️  Warning: Allows all origins (not recommended for production)\n")
			}
		}

		// Check for wildcard origin (warning but not error)
		if allowOrigin == "*" && !quiet {
			fmt.Printf("   ⚠️  Warning: Allows all origins (not recommended for production)\n")
		}

		// Show allowed methods
		allowMethods := corsHeaders["Access-Control-Allow-Methods"]
		if allowMethods != "" && !quiet {
			fmt.Printf("   Allowed Methods: %s\n", allowMethods)
		}

		// Show allowed headers
		allowHeaders := corsHeaders["Access-Control-Allow-Headers"]
		if allowHeaders != "" && !quiet {
			fmt.Printf("   Allowed Headers: %s\n", allowHeaders)
		}

		// Check credentials
		allowCredentials := corsHeaders["Access-Control-Allow-Credentials"]
		if !quiet {
			if allowCredentials == "true" {
				fmt.Printf("   Credentials: Allowed\n")
			} else {
				fmt.Printf("   Credentials: Not allowed\n")
			}
		}

		// Show max age
		maxAge := corsHeaders["Access-Control-Max-Age"]
		if maxAge != "" && !quiet {
			fmt.Printf("   Max Age: %s seconds\n", maxAge)
		}

		// Show exposed headers
		exposeHeaders := corsHeaders["Access-Control-Expose-Headers"]
		if exposeHeaders != "" && !quiet {
			fmt.Printf("   Exposed Headers: %s\n", exposeHeaders)
		}
	}

	// Show all headers in verbose mode
	if verbose && !quiet {
		fmt.Println("\n=== All Response Headers ===")
		for name, values := range resp.Header {
			fmt.Printf("%s: %s\n", name, strings.Join(values, ", "))
		}
	}

	// Return exit code:
	// 0 = CORS enabled (success)
	// 1 = CORS not enabled (failure)
	// 2 = HTTP error status codes (4xx, 5xx)
	if resp.StatusCode >= 400 {
		exitCode = 2
	}

	return exitCode
}