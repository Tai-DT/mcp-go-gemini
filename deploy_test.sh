#!/bin/bash

# Deploy và test MCP Go Gemini Server

echo "🚀 MCP Go Gemini Server - Deployment & Test"
echo "==========================================="

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker first."
    exit 1
fi

echo "✅ Docker is running"

# Build Docker image
echo "🔨 Building Docker image..."
docker build -t mcp-go-gemini:latest .

if [ $? -eq 0 ]; then
    echo "✅ Docker image built successfully"
else
    echo "❌ Failed to build Docker image"
    exit 1
fi

# Test with docker run
echo "🧪 Testing Docker container..."
echo "Starting MCP server in Docker..."

# Run container in background
CONTAINER_ID=$(docker run -d \
    -e GEMINI_API_KEY="AIzaSyC0MdgM40z_WUtT75DXtsQLCiAuo1TfOwk" \
    --name mcp-go-gemini-test \
    mcp-go-gemini:latest)

if [ $? -eq 0 ]; then
    echo "✅ Container started with ID: $CONTAINER_ID"
    
    # Wait a bit for startup
    sleep 3
    
    # Check container status
    echo "📊 Container status:"
    docker ps | grep mcp-go-gemini-test
    
    # Show container logs
    echo "📋 Container logs:"
    docker logs mcp-go-gemini-test
    
    # Cleanup
    echo "🧹 Cleaning up test container..."
    docker stop mcp-go-gemini-test
    docker rm mcp-go-gemini-test
    
    echo "✅ Docker test completed successfully!"
else
    echo "❌ Failed to start container"
    exit 1
fi

# Show Docker images
echo "📦 Available Docker images:"
docker images | grep mcp-go-gemini

echo ""
echo "🎉 Docker setup completed!"
echo "💡 To run the server:"
echo "   docker run -e GEMINI_API_KEY=your-key mcp-go-gemini:latest"
echo "💡 Or use docker-compose:"
echo "   docker-compose up"
