#!/bin/bash

# CORS Test Application - Usage Examples

echo "=== CORS Test Application - Usage Examples ==="
echo

# Example 1: Basic CORS test
echo "1. Basic CORS test:"
echo "   go run main.go -url https://httpbin.org/get"
echo

# Example 2: Test with custom headers
echo "2. Test with custom headers:"
echo "   go run main.go -url https://httpbin.org/headers \\"
echo "     -header \"Authorization: Bearer token123\" \\"
echo "     -header \"X-API-Key: abc123\""
echo

# Example 3: Test with different HTTP method
echo "3. Test with different HTTP method:"
echo "   go run main.go -url https://httpbin.org/post -method POST"
echo

# Example 4: Verbose output
echo "4. Verbose output (show all response headers):"
echo "   go run main.go -url https://httpbin.org/get -verbose"
echo

# Example 5: Quiet mode for scripting
echo "5. Quiet mode (for scripting):"
echo "   go run main.go -url https://httpbin.org/get -quiet"
echo "   echo \$?  # Check exit code"
echo

# Example 6: Multiple headers and verbose
echo "6. Multiple headers with verbose output:"
echo "   go run main.go -url https://httpbin.org/headers \\"
echo "     -header \"Authorization: Bearer token123\" \\"
echo "     -header \"Content-Type: application/json\" \\"
echo "     -header \"X-Custom-Header: custom-value\" \\"
echo "     -method POST \\"
echo "     -verbose"
echo

# Example 7: Testing various endpoints
echo "7. Testing various endpoints:"
echo "   # Test API endpoints"
echo "   go run main.go -url https://api.github.com/users/octocat"
echo "   go run main.go -url https://jsonplaceholder.typicode.com/posts/1"
echo "   go run main.go -url https://httpbin.org/response-headers?Access-Control-Allow-Origin=*"
echo

# Example 8: Exit code handling in scripts
echo "8. Exit code handling in scripts:"
echo "   #!/bin/bash"
echo "   go run main.go -url https://example.com/api -quiet"
echo "   exit_code=\$?"
echo "   case \$exit_code in"
echo "     0) echo \"CORS enabled\" ;;"
echo "     1) echo \"CORS not enabled\" ;;"
echo "     2) echo \"HTTP error\" ;;"
echo "     3) echo \"Network error\" ;;"
echo "   esac"
echo

echo "=== End of Examples ==="