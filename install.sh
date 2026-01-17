#!/bin/bash

# DevShare Backend Installation Script

set -e

echo " DevShare Backend Setup"
echo "========================="

# Check prerequisites
echo ""
echo "Checking prerequisites..."

# Check Go
if ! command -v go &> /dev/null; then
    echo " Go is not installed. Please install Go 1.22+ from https://golang.org/dl/"
    exit 1
fi
echo "✓ Go $(go version | awk '{print $3}')"

# Check PostgreSQL
if ! command -v psql &> /dev/null; then
    echo "  PostgreSQL client not found. Make sure PostgreSQL is installed."
fi

# Install Go dependencies
echo ""
echo "Installing Go dependencies..."
go mod download
echo "✓ Dependencies installed"

# Setup database
echo ""
echo "Setting up database..."
read -p "Database name (default: devshare): " DB_NAME
DB_NAME=${DB_NAME:-devshare}

read -p "Database user (default: devshare): " DB_USER
DB_USER=${DB_USER:-devshare}

read -sp "Database password: " DB_PASSWORD
echo ""

read -p "Database host (default: localhost): " DB_HOST
DB_HOST=${DB_HOST:-localhost}

read -p "Database port (default: 5432): " DB_PORT
DB_PORT=${DB_PORT:-5432}

# Create .env file
echo ""
echo "Creating .env file..."
cat > .env << EOF
PORT=8080
DB_HOST=${DB_HOST}
DB_PORT=${DB_PORT}
DB_USER=${DB_USER}
DB_PASSWORD=${DB_PASSWORD}
DB_NAME=${DB_NAME}
JWT_SECRET=$(openssl rand -base64 32)
DOMAIN=devshare.dev
EOF
echo "✓ .env file created"

# Try to create database
echo ""
echo "Creating database..."
PGPASSWORD=${DB_PASSWORD} createdb -h ${DB_HOST} -p ${DB_PORT} -U ${DB_USER} ${DB_NAME} 2>/dev/null || echo "Database may already exist"

# Build backend
echo ""
echo "Building backend..."
go build -o devshare-server main.go
echo "✓ Backend built successfully"

echo ""
echo "✅ Backend setup complete!"
echo ""
echo "To start the server:"
echo "  ./devshare-server"
echo ""
echo "Server will run on http://localhost:8080"
echo ""
echo "API Documentation: http://localhost:8080/api/health"
