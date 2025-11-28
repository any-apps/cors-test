# CORS Test Application

A simple Go application to test CORS (Cross-Origin Resource Sharing) headers for any URL.

## Features

- Test CORS headers for any URL
- Send custom headers with requests
- Support for different HTTP methods
- Detailed CORS analysis and validation
- Verbose output mode for debugging
- JSON output format for integration
- Comprehensive test suite
- GitHub Actions CI/CD pipeline
- Multiple output formats (text, JSON)
- Configuration file support
- Exit codes for scripting integration

## Installation

Make sure you have Go installed on your system (version 1.21 or later).

```bash
git clone <repository-url>
cd cors-test
go mod tidy
```

## Usage

### Basic Usage

```bash
go run main.go -url https://api.example.com/data
```

### With Custom Headers

```bash
go run main.go -url https://api.example.com/data -header "Authorization: Bearer token123" -header "X-API-Key: abc123"
```

### With Different HTTP Method

```bash
go run main.go -url https://api.example.com/data -method POST
```

### Verbose Output

```bash
go run main.go -url https://api.example.com/data -verbose
```

### Quiet Mode (for scripting)

```bash
go run main.go -url https://api.example.com/data -quiet
echo $?  # Check exit code
```

### All Options Together

```bash
go run main.go -url https://api.example.com/data \
  -header "Authorization: Bearer token123" \
  -header "Content-Type: application/json" \
  -method POST \
  -verbose
```

## Command Line Options

- `-url string`: URL to test for CORS (required)
- `-header string`: Custom headers to send with the request (can be used multiple times)
- `-method string`: HTTP method to use (default: "GET")
- `-verbose`: Show detailed output including all response headers
- `-quiet`: Suppress non-essential output (for scripting use)
- `-output string`: Output format: text, json (default: "text")

## Exit Codes

The application returns different exit codes based on the test results:

- `0`: CORS is properly configured and enabled
- `1`: CORS is not enabled (missing Access-Control-Allow-Origin header)
- `2`: HTTP error (status code 400 or higher)
- `3`: Network or request error

This allows for easy integration into scripts and automation tools.

## Header Format

When using the `-header` flag, use the format `Key: Value`:

```bash
-header "Authorization: Bearer token123"
-header "Content-Type: application/json"
-header "X-Custom-Header: custom-value"
```

## Output

The application will display:

- ✅ CORS status (enabled/disabled)
- Allowed origins
- Allowed methods
- Allowed headers
- Credentials support
- Max age settings
- Exposed headers
- Security warnings (e.g., allowing all origins)

### JSON Output Format

When using `-output json`, the application returns structured JSON data:

```json
{
  "status_code": 200,
  "cors_enabled": true,
  "allow_origin": "*",
  "allow_methods": "GET, POST, PUT, DELETE",
  "allow_headers": "Content-Type, Authorization, X-API-Key",
  "allow_credentials": "false",
  "max_age": "86400",
  "expose_headers": "",
  "warnings": [
    "Allows all origins (not recommended for production)"
  ],
  "url": "https://api.example.com/data",
  "method": "GET",
  "http_error": false
}
```

## Example Output

### Text Format
```
=== CORS Test Results ===
Status Code: 200
✅ CORS: Enabled
   Allowed Origins: *
   ⚠️  Warning: Allows all origins (not recommended for production)
   Allowed Methods: GET, POST, PUT, DELETE
   Allowed Headers: Content-Type, Authorization, X-API-Key
   Credentials: Not allowed
   Max Age: 86400 seconds
```

### JSON Format
```json
{
  "status_code": 200,
  "cors_enabled": true,
  "allow_origin": "*",
  "allow_methods": "GET, POST, PUT, DELETE",
  "allow_headers": "Content-Type, Authorization, X-API-Key",
  "allow_credentials": "false",
  "max_age": "86400",
  "expose_headers": "",
  "warnings": [
    "Allows all origins (not recommended for production)"
  ],
  "url": "https://api.example.com/data",
  "method": "GET",
  "http_error": false
}
```

## Security Notes

- Be cautious when testing with wildcard origins (`*`) in production environments
- Always verify CORS configuration matches your security requirements
- The application automatically sets `Origin: https://example.com` for testing
- JSON output includes warnings about potential security issues

## Building

To build a standalone executable:

```bash
go build -o cors-test main.go
```

Then run:

```bash
./cors-test -url https://api.example.com/data

```

### Using Make (Recommended)

The project includes a `Makefile` with convenient build targets:

```bash
# Build for current platform
make build

# Run full development workflow (format, vet, test, build)
make dev

# Build for all platforms
make build-all

# Run tests
make test

# Run tests with coverage
make coverage

# Clean build artifacts
make clean

# Show all available targets
make help
```
>>>>>>> REPLACE
</insert_content>
```

## Download Pre-built Binaries

Pre-built binaries for multiple platforms are available on the [GitHub Releases](https://github.com/your-username/cors-test/releases) page.

### Supported Platforms

- **Linux** (amd64, arm64)
- **Windows** (amd64, arm64)
- **macOS** (amd64, arm64)

### Installation

1. Go to the [latest release](https://github.com/your-username/cors-test/releases/latest)
2. Download the appropriate binary for your platform
3. Extract and run the executable

**Linux/macOS:**
```bash
# Make executable and run
chmod +x cors-test-linux-amd64
./cors-test-linux-amd64 -url https://api.example.com/data
```

**Windows:**
```cmd
cors-test-windows-amd64.exe -url https://api.example.com/data
```

## GitHub Actions Workflow

This project includes a GitHub Actions workflow that automatically:

- **Tests** the code on every pull request
- **Builds** binaries for multiple platforms on every push to main/develop
- **Creates releases** with downloadable binaries when a version tag is pushed

### Creating a Release

To create a new release:

1. Update the version in `go.mod` if needed
2. Create and push a version tag:
   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

3. The workflow will automatically build binaries and create a GitHub release

### Workflow Features

- **Cross-platform builds** for Linux, Windows, and macOS
- **Multiple architectures** (amd64, arm64)
- **Automated testing** with `go vet` and `go test`
- **Security scanning** with gosec and govulncheck
- **Release notes generation**
- **Artifact management** with 30-day retention

## Testing

The project includes comprehensive tests:

- **Unit tests** for core functionality
- **Integration tests** for CLI behavior
- **Benchmark tests** for performance
- **Security scanning** for vulnerabilities

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make coverage

# Run benchmark tests
go test -bench=.

# Run integration tests
go test ./tests/...
```

## Configuration

The application supports configuration through command-line flags. For more complex configurations, you can use the example configuration file provided in `config.example.json`.

## Examples

See the `examples/` directory for usage examples and scripts:

```bash
# Run usage examples
bash examples/usage_examples.sh
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run `make dev` to ensure all checks pass
6. Submit a pull request

## License

MIT License - see the [LICENSE](LICENSE) file for details.