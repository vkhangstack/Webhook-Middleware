# Webhook Middleware

A production-ready webhook middleware service built with Go that receives admin operator registration data via RESTful API, validates them with a secret key, stores them in SQLite database, sends logs to Logstash, and forwards notifications to Zalo using the go-zalo-bot SDK.

## Features

- ✅ **RESTful API** - Receive admin operator registration data via HTTP POST
- 🔒 **Secret Key Authentication** - Validates requests using `X-Secret-Key` header
- 💾 **SQLite Database** - Persistently stores admin operator data for querying and management
- 📊 **Logstash Integration** - Sends structured logs to Logstash for centralized logging
- 💬 **Zalo Bot Integration** - Sends registration notifications to Zalo messenger
- 🚀 **Graceful Shutdown** - Handles interrupt signals properly
- 🏥 **Health Check Endpoint** - Monitor service health
- 📝 **Request Logging** - Logs all incoming requests with timing
- ⚙️ **Environment-based Configuration** - Configure via environment variables

## Architecture

```
┌─────────────┐         ┌──────────────────┐         ┌─────────────┐
│   Webhook   │────────▶│  Webhook         │────────▶│   SQLite    │
│   Source    │         │  Middleware      │         │  Database   │
└─────────────┘         │                  │         └─────────────┘
                        │  - Validates     │
                        │  - Stores        │         ┌─────────────┐
                        │  - Processes     │────────▶│  Logstash   │
                        │  - Logs          │         └─────────────┘
                        │                  │
                        │                  │         ┌─────────────┐
                        │                  │────────▶│  Zalo Bot   │
                        │                  │         └─────────────┘
                        └──────────────────┘
```

## Project Structure

```
webhook-middleware/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── config/
│   └── config.go                # Configuration management
├── internal/
│   ├── database/
│   │   ├── db.go                # Database connection and migrations
│   │   └── webhook_repository.go # Webhook CRUD operations
│   ├── handler/
│   │   └── webhook.go           # Webhook HTTP handlers
│   ├── logger/
│   │   └── logstash.go          # Logstash logger implementation
│   ├── middleware/
│   │   └── auth.go              # Secret key validation middleware
│   └── zalo/
│       └── client.go            # Zalo bot client wrapper
├── pkg/
│   └── models/
│       └── webhook.go           # Data models
├── data/
│   └── webhook.db               # SQLite database (auto-created)
├── .env.example                 # Example environment variables
├── go.mod                       # Go module file
└── README.md                    # This file
```

## Prerequisites

- Go 1.24+ installed
- Logstash server (optional)
- Zalo Official Account credentials (optional)

## Installation

### 1. Clone or navigate to the project directory

```bash
cd webhook-middleware
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Configure environment variables

Copy the example environment file and update with your values:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```bash
# Required
SECRET_KEY=your-strong-secret-key-here

# Optional: Logstash (disable if not using)
LOGSTASH_ENABLED=true
LOGSTASH_HOST=localhost
LOGSTASH_PORT=5044
LOGSTASH_PROTOCOL=tcp

# Optional: Zalo (disable if not using)
ZALO_ENABLED=true
ZALO_APP_ID=your-app-id
ZALO_APP_SECRET=your-app-secret
ZALO_OA_ID=your-oa-id
ZALO_RECIPIENT_ID=recipient-user-id
```

### 4. Build the application

```bash
go build -o webhook-server ./cmd/server
```

### 5. Run the server

```bash
# Load environment variables and run
export $(cat .env | xargs) && ./webhook-server
```

Or run directly with Go:

```bash
export $(cat .env | xargs) && go run ./cmd/server/main.go
```

### 6. Quick Test

Once the server is running, test the admin operator registration:

```bash
# Register a new admin operator
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -H "X-Secret-Key: your-secret-key-here" \
  -d '{
    "zalo_id": "1234567890",
    "name": "John Doe",
    "avatar_url": "https://example.com/avatar.jpg"
  }'

# Check the database
sqlite3 ./data/webhook.db "SELECT * FROM admin_operator;"
```

## Usage

### Health Check

Check if the server is running:

```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "healthy",
  "timestamp": "2025-11-15T10:30:00Z",
  "service": "webhook-middleware"
}
```

### Register Admin Operator

Send admin operator registration data with authentication:

```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -H "X-Secret-Key: your-secret-key-here" \
  -d '{
    "id": "optional-custom-id",
    "zalo_id": "1234567890",
    "name": "John Doe",
    "avatar_url": "https://example.com/avatar.jpg"
  }'
```

**Required fields:**
- `zalo_id` (string) - Zalo user ID

**Optional fields:**
- `id` (string) - Custom ID (auto-generated if not provided)
- `name` (string) - Operator name
- `avatar_url` (string) - Avatar URL

Response:
```json
{
  "success": true,
  "message": "Admin operator saved successfully",
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Note:** If an operator with the same `id` already exists, the record will be updated (upsert operation).

### Error Responses

**Missing Secret Key:**
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -d '{}'
```

Response (401):
```json
{
  "success": false,
  "message": "Missing secret key in header"
}
```

**Invalid Secret Key:**
```bash
curl -X POST http://localhost:8080/webhook \
  -H "X-Secret-Key: wrong-key" \
  -d '{}'
```

Response (401):
```json
{
  "success": false,
  "message": "Invalid secret key"
}
```

## Configuration Reference

### Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `SERVER_PORT` | No | 8080 | HTTP server port |
| `SERVER_HOST` | No | 0.0.0.0 | HTTP server host |
| `SECRET_KEY` | **Yes** | - | Secret key for webhook authentication |
| `DATABASE_PATH` | No | ./data/webhook.db | Path to SQLite database file |
| `LOGSTASH_ENABLED` | No | true | Enable/disable Logstash logging |
| `LOGSTASH_HOST` | No | localhost | Logstash server hostname |
| `LOGSTASH_PORT` | No | 5044 | Logstash server port |
| `LOGSTASH_PROTOCOL` | No | tcp | Logstash connection protocol |
| `ZALO_ENABLED` | No | true | Enable/disable Zalo notifications |
| `ZALO_BOT_TOKEN` | Conditional* | - | Zalo bot token |
| `ZALO_RECIPIENT_ID` | No | - | Comma-separated list of recipient IDs |

*Required when `ZALO_ENABLED=true`

## Database

The application uses SQLite to persistently store admin operator data. The database is automatically created and migrated on startup.

### Database Schema

**admin_operator** table:
- `id` (TEXT, PRIMARY KEY) - Operator ID
- `zalo_id` (TEXT) - Zalo user ID
- `name` (TEXT) - Operator name
- `avatar_url` (TEXT) - Avatar URL
- `created_at` (DATETIME) - Record creation time
- `updated_at` (DATETIME) - Last update time

**webhook_events** table (available but not actively used):
- `id` (TEXT, PRIMARY KEY) - Unique event identifier
- `type` (TEXT) - Event type
- `timestamp` (DATETIME) - Event timestamp
- `data` (TEXT) - JSON-encoded event data
- `remote_addr` (TEXT) - IP address of the sender
- `created_at` (DATETIME) - Record creation time

### Querying the Database

You can query the database directly using SQLite tools:

```bash
# Install sqlite3 command-line tool
sudo apt-get install sqlite3  # Ubuntu/Debian
brew install sqlite3          # macOS

# Query the database
sqlite3 ./data/webhook.db

# Example queries:
# Get all admin operators
SELECT * FROM admin_operator ORDER BY created_at DESC;

# Get operator by Zalo ID
SELECT * FROM admin_operator WHERE zalo_id = '1234567890';

# Count total operators
SELECT COUNT(*) as total_operators FROM admin_operator;

# Get recently updated operators
SELECT * FROM admin_operator WHERE updated_at > datetime('now', '-1 hour');

# Get operators with names
SELECT id, zalo_id, name FROM admin_operator WHERE name IS NOT NULL AND name != '';
```

### Database Repository Methods

The `AdminOperatorRepository` provides these methods:
- `Save(operator)` - Save or update an admin operator (upsert)
- `GetByID(id)` - Retrieve an operator by ID
- `GetByZaloID(zaloID)` - Retrieve an operator by Zalo ID
- `GetAll(limit, offset)` - Get all operators with pagination
- `Count()` - Count all operators
- `Delete(id)` - Delete an operator by ID

## Integrating go-zalo-bot SDK

The current implementation includes a placeholder for the Zalo bot SDK. To integrate the actual SDK:

### 1. Install the go-zalo-bot SDK

```bash
go get github.com/your-org/go-zalo-bot
```

### 2. Update `internal/zalo/client.go`

Replace the mock implementation in the `mockSendMessage` method with actual SDK calls. See the comments in `internal/zalo/client.go:65-77` for guidance.

Example integration:
```go
import "github.com/your-org/go-zalo-bot"

// In NewClient
zaloClient := zalobot.NewClient(cfg.AppID, cfg.AppSecret)

// In SendTextMessage
req := &zalobot.SendTextMessageRequest{
    RecipientID: recipientID,
    Message: message,
}
resp, err := zaloClient.SendTextMessage(req)
```

## Deployment

### Using systemd (Linux)

Create `/etc/systemd/system/webhook-middleware.service`:

```ini
[Unit]
Description=Webhook Middleware Service
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/webhook-middleware
EnvironmentFile=/opt/webhook-middleware/.env
ExecStart=/opt/webhook-middleware/webhook-server
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl enable webhook-middleware
sudo systemctl start webhook-middleware
sudo systemctl status webhook-middleware
```

### Using Docker

The project includes a production-ready Dockerfile using Debian and Docker Compose for easy deployment.

**Quick Start:**
```bash
# Option 1: Using the build script
./build-docker.sh

# Option 2: Using Docker Compose
docker-compose up -d

# Option 3: Manual build and run
docker build -t webhook-middleware .
docker run -d -p 8080:8080 --env-file .env -v webhook-data:/app/data webhook-middleware
```

**Features:**
- Multi-stage build for optimized image size
- Debian-based for better compatibility with SQLite
- Runs as non-root user for security
- Persistent data storage with Docker volumes
- Health checks included

See [DOCKER.md](DOCKER.md) for complete Docker deployment documentation including:
- Production deployment strategies
- Nginx reverse proxy setup
- Data backup and restore
- Troubleshooting guide

## Development

### Run tests (when implemented)

```bash
go test ./...
```

### Format code

```bash
go fmt ./...
```

### Lint code

```bash
golangci-lint run
```

### Security Testing

Run the comprehensive security test suite:

```bash
# Start the server
export SECRET_KEY="your-secret-key-here"
./webhook-server &

# Run security tests
./test_security.sh
```

The test suite validates:
- SQL injection prevention
- Input validation and sanitization
- Null byte injection protection
- Buffer overflow protection
- URL validation

## Security

### 🛡️ Security Features

This application implements multiple layers of security:

1. **SQL Injection Prevention**
   - All database queries use parameterized statements
   - User input is never concatenated into SQL queries
   - Database driver automatically escapes all parameters

2. **Input Validation & Sanitization**
   - **Validation first**: Checks for dangerous characters and rejects malicious input
   - Field length limits enforced
   - Character validation (alphanumeric, numeric, URL formats)
   - Null bytes cause validation failure (rejected with 400 error)
   - **Sanitization after**: Only trims whitespace after validation passes
   - Regex-based validation for IDs and URLs

3. **Authentication**
   - Secret key required via `X-Secret-Key` header
   - Constant-time comparison prevents timing attacks
   - Minimum 8-character key length required

4. **DoS Prevention**
   - Request body size limited to 1MB
   - Connection timeouts configured (15s read/write, 60s idle)
   - Health endpoint requires authentication

5. **Validation Rules**
   - **ID**: Max 100 chars, alphanumeric + dash/underscore only
   - **Zalo ID**: Max 100 chars, numeric only, required
   - **Name**: Max 255 chars, no null bytes
   - **Avatar URL**: Max 2048 chars, valid HTTP/HTTPS URL only

### 🔒 Security Best Practices

1. **Use strong secret keys** (generate with `openssl rand -base64 32`)
2. **Enable HTTPS** in production (use Nginx/Caddy reverse proxy)
3. **Rotate secret keys** every 90 days
4. **Set proper database permissions** (`chmod 600 ./data/webhook.db`)
5. **Implement rate limiting** at reverse proxy level
6. **Monitor failed authentication attempts**

See [SECURITY.md](SECURITY.md) for complete security documentation.

## Logging

The service logs to:
1. **Standard output** - All requests and operations
2. **Logstash** - Structured JSON logs (when enabled)

Logstash log format:
```json
{
  "@timestamp": "2025-11-15T10:30:00Z",
  "level": "info",
  "message": "Webhook event received: order.created",
  "service": "webhook-middleware",
  "event_type": "order.created",
  "event_id": "550e8400-e29b-41d4-a716-446655440000",
  "event_data": {...},
  "remote_addr": "192.168.1.100:54321",
  "status_code": 200
}
```

## Security Considerations

- Always use a strong, randomly generated secret key
- Use HTTPS in production (add reverse proxy like Nginx)
- Keep environment variables secure (never commit `.env` to version control)
- Rotate secret keys periodically
- Monitor failed authentication attempts

## Troubleshooting

### Connection refused to Logstash

- Verify Logstash is running and listening on the configured port
- Check firewall rules
- Set `LOGSTASH_ENABLED=false` to disable if not needed

### Zalo messages not sending

- Verify Zalo credentials are correct
- Check Zalo OA has necessary permissions
- Review logs for specific error messages
- Set `ZALO_ENABLED=false` to disable temporarily

### Server won't start

- Ensure port is not already in use: `lsof -i :8080`
- Verify all required environment variables are set
- Check logs for specific error messages

## License

MIT License - feel free to use this in your projects!

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
