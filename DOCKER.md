# Docker Deployment Guide

This guide covers building and deploying the Webhook Middleware using Docker.

## 📋 Prerequisites

- Docker 20.10+ installed
- Docker Compose 2.0+ (optional, for easier deployment)
- `.env` file with required configuration

## 🏗️ Building the Docker Image

### Option 1: Using Docker CLI

```bash
# Build the image
docker build -t webhook-middleware:latest .

# Build with specific tag
docker build -t webhook-middleware:v1.0.0 .
```

### Option 2: Using Docker Compose

```bash
# Build the image
docker-compose build

# Build without cache
docker-compose build --no-cache
```

## 🚀 Running the Container

### Option 1: Using Docker CLI

**Basic run:**
```bash
docker run -d \
  --name webhook-middleware \
  -p 8080:8080 \
  --env-file .env \
  -v webhook-data:/app/data \
  webhook-middleware:latest
```

**Run with custom configuration:**
```bash
docker run -d \
  --name webhook-middleware \
  -p 8080:8080 \
  -e SERVER_PORT=8080 \
  -e SECRET_KEY="your-secret-key-here" \
  -e DATABASE_PATH=/app/data/webhook.db \
  -e LOGSTASH_ENABLED=false \
  -e ZALO_ENABLED=false \
  -v webhook-data:/app/data \
  webhook-middleware:latest
```

### Option 2: Using Docker Compose

**Create `.env` file:**
```bash
cp .env.example .env
# Edit .env with your configuration
```

**Start the service:**
```bash
# Start in detached mode
docker-compose up -d

# Start with logs
docker-compose up

# Stop the service
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

## 📊 Container Management

### View logs
```bash
# Docker CLI
docker logs webhook-middleware

# Follow logs
docker logs -f webhook-middleware

# Docker Compose
docker-compose logs -f
```

### Check status
```bash
# Docker CLI
docker ps | grep webhook-middleware
docker stats webhook-middleware

# Docker Compose
docker-compose ps
```

### Execute commands in container
```bash
# Docker CLI
docker exec -it webhook-middleware /bin/bash

# Check database
docker exec -it webhook-middleware sqlite3 /app/data/webhook.db "SELECT COUNT(*) FROM admin_operator;"

# Docker Compose
docker-compose exec webhook-middleware /bin/bash
```

### Restart container
```bash
# Docker CLI
docker restart webhook-middleware

# Docker Compose
docker-compose restart
```

## 💾 Data Persistence

The database is stored in a Docker volume for persistence:

```bash
# List volumes
docker volume ls | grep webhook

# Inspect volume
docker volume inspect webhook-data

# Backup database
docker run --rm \
  -v webhook-data:/app/data \
  -v $(pwd):/backup \
  debian:bookworm-slim \
  tar czf /backup/webhook-backup-$(date +%Y%m%d-%H%M%S).tar.gz -C /app/data .

# Restore database
docker run --rm \
  -v webhook-data:/app/data \
  -v $(pwd):/backup \
  debian:bookworm-slim \
  tar xzf /backup/webhook-backup-YYYYMMDD-HHMMSS.tar.gz -C /app/data
```

## 🔧 Environment Variables

All configuration is done via environment variables. See `.env.example` for available options:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `SERVER_PORT` | No | 8080 | HTTP server port |
| `SECRET_KEY` | **Yes** | - | Authentication secret key |
| `DATABASE_PATH` | No | /app/data/webhook.db | SQLite database path |
| `LOGSTASH_ENABLED` | No | false | Enable Logstash logging |
| `ZALO_ENABLED` | No | false | Enable Zalo notifications |

## 🌐 Networking

### Expose to internet with reverse proxy

**Using Nginx:**
```nginx
server {
    listen 443 ssl http2;
    server_name webhook.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

**Using Traefik with Docker Compose:**
```yaml
services:
  webhook-middleware:
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.webhook.rule=Host(`webhook.example.com`)"
      - "traefik.http.routers.webhook.tls=true"
      - "traefik.http.routers.webhook.tls.certresolver=letsencrypt"
```

## 🔒 Security Best Practices

### 1. Use secrets management
```bash
# Don't commit .env to version control
echo ".env" >> .gitignore

# Use Docker secrets (Swarm mode)
docker secret create webhook_secret_key ./secret_key.txt
```

### 2. Run as non-root user
The Dockerfile already creates and uses a non-root user (`appuser`).

### 3. Limit resources
```yaml
# In docker-compose.yml
services:
  webhook-middleware:
    deploy:
      resources:
        limits:
          cpus: '0.5'
          memory: 512M
        reservations:
          cpus: '0.25'
          memory: 256M
```

### 4. Use read-only filesystem
```bash
docker run -d \
  --name webhook-middleware \
  --read-only \
  -v webhook-data:/app/data \
  webhook-middleware:latest
```

## 🧪 Testing the Deployment

### 1. Health check
```bash
# Test health endpoint
curl -H "X-Secret-Key: your-secret-key" http://localhost:8080/health
```

### 2. Register admin operator
```bash
curl -X POST http://localhost:8080/webhook \
  -H "Content-Type: application/json" \
  -H "X-Secret-Key: your-secret-key" \
  -d '{
    "zalo_id": "1234567890",
    "name": "Test User",
    "avatar_url": "https://example.com/avatar.jpg"
  }'
```

### 3. Check database
```bash
docker exec -it webhook-middleware sqlite3 /app/data/webhook.db \
  "SELECT * FROM admin_operator;"
```

## 📈 Production Deployment

### Multi-container setup with Docker Compose

```yaml
version: '3.8'

services:
  webhook-middleware:
    image: webhook-middleware:latest
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      - SECRET_KEY=${SECRET_KEY}
      - LOGSTASH_HOST=logstash
      - LOGSTASH_ENABLED=true
    volumes:
      - webhook-data:/app/data
    depends_on:
      - logstash
    networks:
      - webhook-network

  logstash:
    image: docker.elastic.co/logstash/logstash:8.11.0
    volumes:
      - ./logstash.conf:/usr/share/logstash/pipeline/logstash.conf
    ports:
      - "5044:5044"
    networks:
      - webhook-network

  nginx:
    image: nginx:latest
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
      - ./certs:/etc/nginx/certs
    depends_on:
      - webhook-middleware
    networks:
      - webhook-network

volumes:
  webhook-data:

networks:
  webhook-network:
```

## 🐛 Troubleshooting

### Container won't start
```bash
# Check logs
docker logs webhook-middleware

# Common issues:
# 1. Missing environment variables
# 2. Port already in use
# 3. Permission issues with volumes
```

### Database connection errors
```bash
# Check volume exists
docker volume inspect webhook-data

# Check permissions
docker exec -it webhook-middleware ls -la /app/data

# Recreate volume
docker-compose down -v
docker-compose up -d
```

### Build errors
```bash
# Clean build
docker-compose build --no-cache

# Check go.mod
docker run --rm -v $(pwd):/app -w /app golang:1.24-bookworm go mod verify
```

## 🔄 Updates and Maintenance

### Update to new version
```bash
# Pull latest code
git pull

# Rebuild image
docker-compose build

# Restart with new image
docker-compose up -d
```

### Database migration
```bash
# Backup first!
docker exec webhook-middleware sqlite3 /app/data/webhook.db ".backup /app/data/backup.db"

# Apply migrations (automatic on startup)
docker-compose restart
```

## 📚 Additional Resources

- [Docker Documentation](https://docs.docker.com/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [SQLite in Docker](https://github.com/docker-library/docs/blob/master/sqlite/README.md)
