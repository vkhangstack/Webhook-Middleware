# Security Features

This document outlines the security measures implemented in the Webhook Middleware to protect against common vulnerabilities.

## 🛡️ SQL Injection Prevention

### Parameterized Queries

All database operations use **parameterized queries** (prepared statements) which completely prevent SQL injection attacks. The database driver automatically escapes all user input.

**Example:**
```go
// ✅ SAFE - Parameterized query
query := "SELECT * FROM admin_operator WHERE zalo_id = ?"
db.QueryRow(query, userInput)

// ❌ UNSAFE - String concatenation (NOT used in this project)
query := "SELECT * FROM admin_operator WHERE zalo_id = '" + userInput + "'"
```

All queries in the following files use parameterized queries:
- `internal/database/admin_operator_repository.go`
- `internal/database/webhook_repository.go`
- `internal/database/db.go`

### Input Validation

Input validation layer (`internal/validator/validator.go`) provides:

1. **Field Length Limits:**
   - ID: 100 characters
   - Zalo ID: 100 characters
   - Name: 255 characters
   - Avatar URL: 2048 characters

2. **Character Validation:**
   - **ID**: Only alphanumeric, dash, and underscore (`^[a-zA-Z0-9_-]+$`)
   - **Zalo ID**: Only numeric (`^[0-9]+$`)
   - **Avatar URL**: Valid HTTP/HTTPS URL format

3. **Validation & Sanitization Process:**
   - **Step 1: Validation** - Checks for dangerous characters (null bytes, invalid formats)
   - **Step 2: Sanitization** - Only trims whitespace after validation passes
   - Null bytes (`\x00`) cause validation to fail and reject the request
   - Ensures malicious input is rejected before any processing

## 🔒 Authentication & Authorization

### Secret Key Authentication

- All webhook endpoints require `X-Secret-Key` header
- Uses constant-time string comparison to prevent timing attacks
- Minimum key length: 8 characters
- Configurable via `SECRET_KEY` environment variable

**Example Request:**
```bash
curl -X POST http://localhost:8080/webhook \
  -H "X-Secret-Key: your-secret-key-here" \
  -H "Content-Type: application/json" \
  -d '{"zalo_id":"123"}'
```

### Health Check Protection

The `/health` endpoint also requires authentication to prevent information disclosure.

## 🚫 Denial of Service (DoS) Prevention

### Request Size Limiting

- Maximum request body size: **1MB**
- Implemented using `http.MaxBytesReader`
- Prevents memory exhaustion attacks

### Connection Timeouts

Server configured with reasonable timeouts:
- Read timeout: 15 seconds
- Write timeout: 15 seconds
- Idle timeout: 60 seconds

## 🔍 Input Validation Examples

### Valid Inputs

```json
{
  "id": "user-123",
  "zalo_id": "1234567890",
  "name": "John Doe",
  "avatar_url": "https://example.com/avatar.jpg"
}
```

### Rejected Inputs

#### SQL Injection Attempts
```json
{
  "zalo_id": "123; DROP TABLE admin_operator; --"
}
// ❌ Rejected: zalo_id must be numeric
```

```json
{
  "id": "test-id; DELETE FROM admin_operator;"
}
// ❌ Rejected: id contains invalid characters
```

#### Null Byte Injection
```json
{
  "name": "Test\u0000User"
}
// ❌ Rejected: name contains invalid null bytes
```

#### Invalid URL Format
```json
{
  "avatar_url": "javascript:alert('XSS')"
}
// ❌ Rejected: avatar_url must be HTTP or HTTPS
```

#### Oversized Fields
```json
{
  "zalo_id": "12345678901234567890..." // 150 characters
}
// ❌ Rejected: zalo_id exceeds maximum length
```

## 🧪 Security Testing

### Running Security Tests

A comprehensive security test suite is provided:

```bash
# Start the server
export SECRET_KEY="test-secret-123"
./webhook-server &

# Run security tests
./test_security.sh
```

The test suite includes:
1. SQL injection attempts (DROP TABLE, UNION SELECT, etc.)
2. Null byte injection
3. XSS attempts
4. Buffer overflow attempts
5. Invalid URL formats
6. Special character handling
7. Valid request verification

## 📋 Security Checklist

- ✅ **SQL Injection**: Prevented via parameterized queries
- ✅ **XSS**: Input validation and sanitization
- ✅ **DoS**: Request size limits and timeouts
- ✅ **Authentication**: Secret key required for all endpoints
- ✅ **Timing Attacks**: Constant-time comparison for secrets
- ✅ **Null Byte Injection**: Filtered in sanitization
- ✅ **Buffer Overflow**: Field length limits enforced
- ✅ **Information Disclosure**: Health endpoint protected
- ✅ **HTTPS Ready**: Works behind reverse proxy (Nginx/Caddy)

## 🔐 Best Practices

### Deployment Recommendations

1. **Use Strong Secret Keys**
   ```bash
   # Generate a secure random key
   openssl rand -base64 32
   ```

2. **Enable HTTPS**
   - Use Nginx or Caddy as reverse proxy
   - Never transmit secret keys over HTTP
   - Example Nginx config:
   ```nginx
   server {
       listen 443 ssl http2;
       server_name webhook.example.com;

       ssl_certificate /path/to/cert.pem;
       ssl_certificate_key /path/to/key.pem;

       location / {
           proxy_pass http://localhost:8080;
           proxy_set_header X-Real-IP $remote_addr;
           proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
       }
   }
   ```

3. **Rotate Secret Keys Periodically**
   - Change `SECRET_KEY` every 90 days
   - Update all webhook sources with new key

4. **Monitor Failed Authentication Attempts**
   - Check logs for repeated 401 errors
   - Implement rate limiting at reverse proxy level

5. **Database Permissions**
   ```bash
   # Set proper file permissions
   chmod 600 ./data/webhook.db
   ```

6. **Rate Limiting**
   - Implement at reverse proxy level
   - Example with Nginx:
   ```nginx
   limit_req_zone $binary_remote_addr zone=webhook:10m rate=10r/s;

   location /webhook {
       limit_req zone=webhook burst=20;
       proxy_pass http://localhost:8080;
   }
   ```

## 🐛 Reporting Security Issues

If you discover a security vulnerability, please email: [your-security-email]

**Please do not:**
- Open a public GitHub issue
- Disclose the vulnerability publicly before it's fixed

## 📚 References

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [OWASP SQL Injection Prevention](https://cheatsheetseries.owasp.org/cheatsheets/SQL_Injection_Prevention_Cheat_Sheet.html)
- [Go Security Best Practices](https://github.com/OWASP/Go-SCP)
