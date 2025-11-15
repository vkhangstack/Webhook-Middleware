#!/bin/bash

# Docker Build Script for Webhook Middleware
# This script builds and optionally tests the Docker image

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
IMAGE_NAME="webhook-middleware"
IMAGE_TAG="${1:-latest}"
PLATFORM="${2:-linux/amd64}"

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Webhook Middleware Docker Build${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo -e "${RED}Error: Docker is not installed${NC}"
    exit 1
fi

# Check if .env file exists
if [ ! -f .env ]; then
    echo -e "${YELLOW}Warning: .env file not found${NC}"
    echo "Creating from .env.example..."
    if [ -f .env.example ]; then
        cp .env.example .env
        echo -e "${GREEN}Created .env file. Please edit it with your configuration.${NC}"
    else
        echo -e "${RED}Error: .env.example not found${NC}"
        exit 1
    fi
fi

# Build the Docker image
echo -e "${BLUE}Building Docker image: ${IMAGE_NAME}:${IMAGE_TAG}${NC}"
echo "Platform: ${PLATFORM}"
echo ""

docker build \
    --platform "${PLATFORM}" \
    -t "${IMAGE_NAME}:${IMAGE_TAG}" \
    -f Dockerfile \
    .

if [ $? -eq 0 ]; then
    echo ""
    echo -e "${GREEN}✓ Docker image built successfully${NC}"
    echo "Image: ${IMAGE_NAME}:${IMAGE_TAG}"
else
    echo -e "${RED}✗ Docker build failed${NC}"
    exit 1
fi

# Show image information
echo ""
echo -e "${BLUE}Image Information:${NC}"
docker images | grep "${IMAGE_NAME}" | grep "${IMAGE_TAG}"

# Optional: Run quick test
echo ""
read -p "Do you want to run a quick test? (y/N) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo -e "${BLUE}Running test container...${NC}"

    # Check if container already exists
    if docker ps -a --format '{{.Names}}' | grep -q "^${IMAGE_NAME}-test$"; then
        echo "Removing existing test container..."
        docker rm -f "${IMAGE_NAME}-test" > /dev/null 2>&1
    fi

    # Run test container
    docker run -d \
        --name "${IMAGE_NAME}-test" \
        -p 8081:8080 \
        --env-file .env \
        "${IMAGE_NAME}:${IMAGE_TAG}"

    # Wait for container to start
    echo "Waiting for container to start..."
    sleep 3

    # Check if container is running
    if docker ps --format '{{.Names}}' | grep -q "^${IMAGE_NAME}-test$"; then
        echo -e "${GREEN}✓ Container started successfully${NC}"
        echo ""
        echo "Container logs:"
        docker logs "${IMAGE_NAME}-test" 2>&1 | tail -n 10

        echo ""
        echo -e "${BLUE}Test container is running on http://localhost:8081${NC}"
        echo ""
        echo "Commands:"
        echo "  View logs:    docker logs -f ${IMAGE_NAME}-test"
        echo "  Stop:         docker stop ${IMAGE_NAME}-test"
        echo "  Remove:       docker rm -f ${IMAGE_NAME}-test"
    else
        echo -e "${RED}✗ Container failed to start${NC}"
        echo "Logs:"
        docker logs "${IMAGE_NAME}-test" 2>&1
        docker rm -f "${IMAGE_NAME}-test" > /dev/null 2>&1
        exit 1
    fi
fi

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Build completed successfully!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "Next steps:"
echo "  1. Run with Docker:         docker run -d -p 8080:8080 --env-file .env ${IMAGE_NAME}:${IMAGE_TAG}"
echo "  2. Run with Docker Compose: docker-compose up -d"
echo "  3. Push to registry:        docker tag ${IMAGE_NAME}:${IMAGE_TAG} registry.example.com/${IMAGE_NAME}:${IMAGE_TAG}"
echo ""
