# Docker Quick Start Guide

One-page reference for deploying Webhook Middleware with Docker.

## 🚀 Quick Deploy (3 Steps)

```bash
# 1. Configure environment
cp .env.example .env
nano .env  # Edit with your SECRET_KEY

# 2. Start with Docker Compose
docker-compose up -d

# 3. Verify
curl -H "X-Secret-Key: YOUR_KEY" http://localhost:8080/health
```

## 📦 Build Options

### Using Build Script (Recommended)
```bash
./build-docker.sh          # Build latest
./build-docker.sh v1.0.0   # Build with tag
```

### Using Docker Compose
```bash
docker-compose build       # Build image
docker-compose up -d       # Start service
```

### Using Docker CLI
```bash
docker build -t webhook-middleware .
docker run -d -p 8080:8080 --env-file .env webhook-middleware
```

## 🔧 Common Commands

### Container Management
```bash
# Start
docker-compose up -d

# Stop
docker-compose down

# Restart
docker-compose restart

# View logs
docker-compose logs -f

# Check status
docker-compose ps
```

### Data Management
```bash
# Backup database
docker exec webhook-middleware sqlite3 /app/data/webhook.db \
  ".backup /tmp/backup.db"
docker cp webhook-middleware:/tmp/backup.db ./backup-$(date +%Y%m%d).db

# Query database
docker exec -it webhook-middleware sqlite3 /app/data/webhook.db \
  "SELECT COUNT(*) FROM admin_operator;"

# Access container shell
docker exec -it webhook-middleware /bin/bash
```

### Updates
```bash
# Update to new version
git pull
docker-compose build
docker-compose up -d
```

## 🧪 Testing

```bash
# Health check
curl -H "X-Secret-Key: YOUR_KEY" http://localhost:8080/health

# Register operator
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -H "X-Secret-Key: YOUR_KEY" \
  -d '{"zalo_id":"1234567890","name":"Test User"}'
```

## 🔒 Environment Variables (Minimum)

```bash
# Required
SECRET_KEY=your-secret-key-here

# Optional
SERVER_PORT=8080
DATABASE_PATH=/app/data/webhook.db
LOGSTASH_ENABLED=false
ZALO_ENABLED=false
```

## 📊 Monitoring

```bash
# View real-time stats
docker stats webhook-middleware

# View recent logs (last 100 lines)
docker logs --tail 100 webhook-middleware

# Follow logs
docker logs -f webhook-middleware
```

## 🐛 Troubleshooting

### Container won't start
```bash
# Check logs
docker logs webhook-middleware

# Check environment
docker exec webhook-middleware env | grep -E "SECRET|DATABASE"

# Recreate container
docker-compose down
docker-compose up -d
```

### Port already in use
```bash
# Change port in .env
SERVER_PORT=8081

# Or in docker-compose.yml
ports:
  - "8081:8080"
```

### Database issues
```bash
# Check database file
docker exec webhook-middleware ls -la /app/data/

# Reset database (WARNING: deletes data)
docker-compose down -v
docker-compose up -d
```

## 🌐 Production Setup

### With Nginx Reverse Proxy
```nginx
server {
    listen 443 ssl;
    server_name webhook.example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### With Resource Limits
Add to `docker-compose.yml`:
```yaml
deploy:
  resources:
    limits:
      cpus: '0.5'
      memory: 512M
```

## 📚 More Information

- Full documentation: [DOCKER.md](DOCKER.md)
- Application docs: [README.md](README.md)
- Security guide: [SECURITY.md](SECURITY.md)
