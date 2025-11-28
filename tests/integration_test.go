package tests

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestIntegrationBasic(t *testing.T) {
	// Build the binary
	buildCmd := exec.Command("go", "build", "-o", "cors-test-integration", "../main.go")
	err := buildCmd.Run()
	if err != nil {
		t.Fatalf("Failed to build binary: %v", err)
	}
	defer os.Remove("cors-test-integration")

	// Test with a known CORS-enabled endpoint
	cmd := exec.Command("./cors-test-integration", "-url", "https://httpbin.org/get", "-quiet")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check exit code - it should be 0 (CORS enabled) or 2 (HTTP error) but not 3 (network error)
		exitError, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("Failed to run command: %v", err)
		}
		if exitError.ExitCode() == 3 {
			t.Fatalf("Network error occurred: %s", output)
		}
	}

	// The command should run without network errors
	t.Logf("Output: %s", output)
}

func TestIntegrationWithHeaders(t *testing.T) {
	// Build the binary
	buildCmd := exec.Command("go", "build", "-o", "cors-test-integration", "../main.go")
	err := buildCmd.Run()
	if err != nil {
		t.Fatalf("Failed to build binary: %v", err)
	}
	defer os.Remove("cors-test-integration")

	// Test with custom headers
	cmd := exec.Command("./cors-test-integration", 
		"-url", "https://httpbin.org/headers",
		"-header", "X-Test-Header: test-value",
		"-quiet")
	output, err := cmd.CombinedOutput()
	if err != nil {
		exitError, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("Failed to run command: %v", err)
		}
		if exitError.ExitCode() == 3 { // Network error
			t.Fatalf("Network error occurred: %s", output)
		}
	}

	t.Logf("Output with headers: %s", output)
}

func TestIntegrationMethod(t *testing.T) {
	// Build the binary
	buildCmd := exec.Command("go", "build", "-o", "cors-test-integration", "../main.go")
	err := buildCmd.Run()
	if err != nil {
		t.Fatalf("Failed to build binary: %v", err)
	}
	defer os.Remove("cors-test-integration")

	// Test with different HTTP method
	cmd := exec.Command("./cors-test-integration", 
		"-url", "https://httpbin.org/get",
		"-method", "POST",
		"-quiet")
	output, err := cmd.CombinedOutput()
	if err != nil {
		exitError, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("Failed to run command: %v", err)
		}
		if exitError.ExitCode() == 3 { // Network error
			t.Fatalf("Network error occurred: %s", output)
		}
	}

	t.Logf("Output with POST method: %s", output)
}

func TestIntegrationVerbose(t *testing.T) {
	// Build the binary
	buildCmd := exec.Command("go", "build", "-o", "cors-test-integration", "../main.go")
	err := buildCmd.Run()
	if err != nil {
		t.Fatalf("Failed to build binary: %v", err)
	}
	defer os.Remove("cors-test-integration")

	// Test verbose output
	cmd := exec.Command("./cors-test-integration", 
		"-url", "https://httpbin.org/get",
		"-verbose")
	output, err := cmd.CombinedOutput()
	if err != nil {
		exitError, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("Failed to run command: %v", err)
		}
		if exitError.ExitCode() == 3 { // Network error
			t.Fatalf("Network error occurred: %s", output)
		}
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "All Response Headers") {
		t.Log("Expected verbose output to contain 'All Response Headers'")
		t.Logf("Actual output: %s", outputStr)
	}
}

func TestIntegrationExitCodes(t *testing.T) {
	// Build the binary
	buildCmd := exec.Command("go", "build", "-o", "cors-test-integration", "../main.go")
	err := buildCmd.Run()
	if err != nil {
		t.Fatalf("Failed to build binary: %v", err)
	}
	defer os.Remove("cors-test-integration")

	// Test with invalid URL (should return exit code 3)
	cmd := exec.Command("./cors-test-integration", 
		"-url", "http://invalid-url-that-does-not-exist-12345.com",
		"-quiet")
	err = cmd.Run()
	if err == nil {
		t.Fatal("Expected error for invalid URL")
	}
	
	exitError, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("Expected ExitError, got %v", err)
	}
	
	if exitError.ExitCode() != 3 {
		t.Errorf("Expected exit code 3 for network error, got %d", exitError.ExitCode())
	}
}

func TestIntegrationMissingURL(t *testing.T) {
	// Build the binary
	buildCmd := exec.Command("go", "build", "-o", "cors-test-integration", "../main.go")
	err := buildCmd.Run()
	if err != nil {
		t.Fatalf("Failed to build binary: %v", err)
	}
	defer os.Remove("cors-test-integration")

	// Test without URL (should fail)
	cmd := exec.Command("./cors-test-integration")
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("Expected error when URL is missing")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "URL is required") {
		t.Errorf("Expected error message about missing URL, got: %s", outputStr)
	}
}