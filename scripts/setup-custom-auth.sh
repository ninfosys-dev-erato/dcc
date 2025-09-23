#!/bin/bash

# Setup script for custom Carbon UI authentication
set -e

echo "🔧 Setting up Custom Carbon UI Authentication for DCC Admin Panel"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if we're in the right directory
if [ ! -f "docker-compose.yml" ] || [ ! -f "Makefile" ]; then
    print_error "Please run this script from the DCC project root directory"
    exit 1
fi

print_status "Checking prerequisites..."

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    print_error "Docker is not running. Please start Docker and try again."
    exit 1
fi

# Check if required commands exist
for cmd in docker docker-compose make; do
    if ! command -v $cmd &> /dev/null; then
        print_error "$cmd is not installed. Please install it and try again."
        exit 1
    fi
done

print_success "Prerequisites check passed"

# Rebuild the backend to include auth handlers
print_status "Rebuilding backend with authentication handlers..."
if docker-compose build dcc-app; then
    print_success "Backend rebuilt successfully"
else
    print_error "Failed to rebuild backend"
    exit 1
fi

# Rebuild the admin frontend with Carbon UI auth components
print_status "Rebuilding admin frontend with Carbon UI authentication..."
if docker-compose build dcc-admin; then
    print_success "Admin frontend rebuilt successfully"
else
    print_error "Failed to rebuild admin frontend"
    exit 1
fi

# Restart services to apply changes
print_status "Restarting services to apply authentication changes..."
if docker-compose restart authelia dcc-app dcc-admin; then
    print_success "Services restarted successfully"
else
    print_error "Failed to restart services"
    exit 1
fi

# Wait for services to be healthy
print_status "Waiting for services to be ready..."
sleep 10

# Test authentication endpoints
print_status "Testing authentication endpoints..."

# Test health endpoint
if curl -sSf https://api.dcc.local/health > /dev/null 2>&1; then
    print_success "Backend health check passed"
else
    print_warning "Backend health check failed - services may still be starting"
fi

# Test auth login endpoint (should return method not allowed for GET)
if curl -sSf https://admin.dcc.local/auth/api/login > /dev/null 2>&1; then
    print_success "Auth endpoints are accessible"
else
    print_warning "Auth endpoints may not be ready yet"
fi

print_status "Setup completed!"
echo ""
echo "🎉 Custom Carbon UI Authentication has been configured successfully!"
echo ""
echo "📋 Next steps:"
echo "1. Visit https://admin.dcc.local to see the new Carbon UI login"
echo "2. Test login with:"
echo "   - Username: admin@dcc.local"
echo "   - Password: password"
echo ""
echo "🔍 Troubleshooting:"
echo "- Check logs: make docker-logs"
echo "- Restart services: make docker-rebuild"
echo "- View auth logs: docker-compose logs dcc-app | grep auth"
echo ""
echo "📖 For more information, see the DEVELOPER_GUIDE.md"