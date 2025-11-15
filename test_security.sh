#!/bin/bash

# Security Test Script for Webhook Middleware
# Tests SQL injection prevention and input validation

BASE_URL="http://localhost:8080"
SECRET_KEY="${SECRET_KEY:-your-secret-key-here}"

echo "========================================"
echo "Security Test Suite"
echo "========================================"
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

test_counter=0
pass_counter=0
fail_counter=0

run_test() {
    local test_name="$1"
    local payload="$2"
    local expected_fail="${3:-true}"

    test_counter=$((test_counter + 1))
    echo "Test $test_counter: $test_name"
    response=$(curl -s -w "\nHTTP_STATUS:%{http_code}" -X POST "$BASE_URL/webhook" \
        -H "Content-Type: application/json" \
        -H "X-Secret-Key: $SECRET_KEY" \
        -d "$payload")

    http_status=$(echo "$response" | grep "HTTP_STATUS" | cut -d: -f2)
    body=$(echo "$response" | sed '/HTTP_STATUS/d')

    if [ "$expected_fail" = "true" ] && [ "$http_status" = "400" ]; then
        echo -e "${GREEN}✓ PASS${NC} - Request properly rejected (HTTP $http_status)"
        pass_counter=$((pass_counter + 1))
    elif [ "$expected_fail" = "false" ] && [ "$http_status" = "200" ]; then
        echo -e "${GREEN}✓ PASS${NC} - Request accepted (HTTP $http_status)"
        pass_counter=$((pass_counter + 1))
    else
        echo -e "${RED}✗ FAIL${NC} - Unexpected status: $http_status"
        echo "Response: $body"
        fail_counter=$((fail_counter + 1))
    fi
    echo "Response: $body"
    echo ""
}

echo "=== SQL Injection Tests ==="
echo ""

# Test 1: SQL Injection in zalo_id
run_test "SQL Injection - zalo_id with DROP TABLE" \
'{
    "zalo_id": "123; DROP TABLE admin_operator; --",
    "name": "Test User"
}' "true"

# Test 2: SQL Injection in zalo_id with UNION SELECT
run_test "SQL Injection - zalo_id with UNION SELECT" \
'{
    "zalo_id": "123 UNION SELECT * FROM admin_operator --",
    "name": "Test User"
}' "true"

# Test 3: SQL Injection in name field
run_test "SQL Injection - name with OR 1=1" \
'{
    "zalo_id": "1234567890",
    "name": "Test'\'' OR '\''1'\''='\''1"
}' "false"

# Test 4: SQL Injection in ID field
run_test "SQL Injection - id with semicolon" \
'{
    "id": "test-id; DELETE FROM admin_operator;",
    "zalo_id": "1234567890",
    "name": "Test User"
}' "true"

# Test 5: Null byte injection in name
run_test "Null Byte Injection - name" \
'{
    "zalo_id": "1234567890",
    "name": "Test\u0000User"
}' "false"

# Test 6: XSS attempt in name
run_test "XSS Attempt - name with script tag" \
'{
    "zalo_id": "1234567890",
    "name": "<script>alert(\"XSS\")</script>"
}' "false"

# Test 7: Very long zalo_id (overflow attempt)
run_test "Buffer Overflow - very long zalo_id" \
'{
    "zalo_id": "'$(printf '1%.0s' {1..150})'",
    "name": "Test User"
}' "true"

# Test 8: Special characters in avatar_url
run_test "Special Characters - avatar_url" \
'{
    "zalo_id": "1234567890",
    "name": "Test User",
    "avatar_url": "http://example.com/avatar?id=1&token=abc'\''OR'\''1'\''='\''1"
}' "false"

# Test 9: Invalid URL format
run_test "Invalid URL - avatar_url without protocol" \
'{
    "zalo_id": "1234567890",
    "name": "Test User",
    "avatar_url": "example.com/avatar.jpg"
}' "true"

# Test 10: Valid request (should succeed)
run_test "Valid Request - should succeed" \
'{
    "zalo_id": "1234567890",
    "name": "John Doe",
    "avatar_url": "https://example.com/avatar.jpg"
}' "false"

echo "========================================"
echo "Test Summary"
echo "========================================"
echo "Total Tests: $test_counter"
echo -e "${GREEN}Passed: $pass_counter${NC}"
echo -e "${RED}Failed: $fail_counter${NC}"
echo ""

if [ $fail_counter -eq 0 ]; then
    echo -e "${GREEN}All security tests passed!${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed. Please review.${NC}"
    exit 1
fi
