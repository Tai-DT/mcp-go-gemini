#!/bin/bash

# Docker test script for MCP Go Gemini Server

set -e

echo "🐳 Docker Test Script for MCP Go Gemini Server"
echo "=============================================="

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker and try again."
    exit 1
fi

echo "✅ Docker is running"

# Check if .env file exists
if [ ! -f ".env" ]; then
    echo "❌ .env file not found. Please create .env file with GEMINI_API_KEY"
    exit 1
fi

echo "✅ .env file found"

# Load environment variables
source .env

if [ -z "$GEMINI_API_KEY" ]; then
    echo "❌ GEMINI_API_KEY not set in .env file"
    exit 1
fi

echo "✅ GEMINI_API_KEY is set"

# Build Docker image
echo "🔨 Building Docker image..."
docker build -t mcp-go-gemini . || {
    echo "❌ Failed to build Docker image"
    exit 1
}

echo "✅ Docker image built successfully"

# Test Docker image
echo "🧪 Testing Docker image..."
echo "Creating test container..."

# Run container in background for testing
CONTAINER_ID=$(docker run -d --env-file .env mcp-go-gemini)

echo "Container ID: $CONTAINER_ID"

# Wait a moment for container to start
sleep 2

# Check if container is running
if docker ps | grep -q $CONTAINER_ID; then
    echo "✅ Container is running"
else
    echo "❌ Container failed to start"
    echo "Container logs:"
    docker logs $CONTAINER_ID
    docker rm $CONTAINER_ID
    exit 1
fi

# Get container logs
echo "📋 Container logs:"
docker logs $CONTAINER_ID

# Stop and remove container
echo "🧹 Cleaning up..."
docker stop $CONTAINER_ID > /dev/null
docker rm $CONTAINER_ID > /dev/null

echo "✅ Container test completed successfully"

# Test with docker-compose
echo "🐳 Testing with Docker Compose..."
docker-compose up -d

# Wait for service to start
sleep 3

# Check if service is running
if docker-compose ps | grep -q "Up"; then
    echo "✅ Docker Compose service is running"
    
    # Get logs
    echo "📋 Docker Compose logs:"
    docker-compose logs mcp-go-gemini
    
    # Stop service
    docker-compose down
    echo "✅ Docker Compose test completed"
else
    echo "❌ Docker Compose service failed to start"
    docker-compose logs
    docker-compose down
    exit 1
fi

echo ""
echo "🎉 All Docker tests passed!"
echo "🚀 Ready for deployment!"
echo ""
echo "📝 Next steps:"
echo "1. Push to GitHub repository"
echo "2. Set up GitHub Secrets for CI/CD"
echo "3. Deploy to production environment"
