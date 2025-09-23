#!/bin/bash

# ==========================================
# Digital Citizen Charter - Development Setup Script
# ==========================================

set -e  # Exit on any error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper functions
log_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

log_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

log_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

log_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."
    
    local missing_tools=()
    
    if ! command_exists go; then
        missing_tools+=("Go 1.21+")
    fi
    
    if ! command_exists node; then
        missing_tools+=("Node.js 18+")
    fi
    
    if ! command_exists pnpm; then
        missing_tools+=("pnpm")
    fi
    
    if ! command_exists docker; then
        missing_tools+=("Docker")
    fi
    
    if ! command_exists docker-compose; then
        missing_tools+=("Docker Compose")
    fi
    
    if [ ${#missing_tools[@]} -gt 0 ]; then
        log_error "Missing required tools:"
        for tool in "${missing_tools[@]}"; do
            echo "  - $tool"
        done
        echo ""
        echo "Please install the missing tools and run this script again."
        exit 1
    fi
    
    log_success "All prerequisites are installed"
}

# Setup environment files
setup_env_files() {
    log_info "Setting up environment files..."
    
    if [ ! -f .env ]; then
        cp .env.example .env
        log_success "Created .env"
    else
        log_warning ".env already exists, skipping"
    fi
    
    if [ ! -f web/.env ]; then
        cp web/.env.example web/.env
        log_success "Created web/.env"
    else
        log_warning "web/.env already exists, skipping"
    fi
    
    if [ ! -f admin/.env ]; then
        cp admin/.env.example admin/.env
        log_success "Created admin/.env"
    else
        log_warning "admin/.env already exists, skipping"
    fi
}

# Install Go tools
install_go_tools() {
    log_info "Installing Go development tools..."
    
    go install github.com/99designs/gqlgen@v0.17.80
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.25.0
    go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.17.0
    go install github.com/cosmtrek/air@v1.49.0
    
    log_success "Go tools installed"
}

# Install frontend dependencies
install_frontend_deps() {
    log_info "Installing frontend dependencies..."
    
    # Web frontend
    cd web
    pnpm install
    cd ..
    log_success "Web frontend dependencies installed"
    
    # Admin frontend
    cd admin
    pnpm install
    cd ..
    log_success "Admin frontend dependencies installed"
}

# Generate SSL certificates
generate_certs() {
    log_info "Generating SSL certificates..."
    
    if [ -f "./scripts/generate-certs.sh" ]; then
        chmod +x ./scripts/generate-certs.sh
        ./scripts/generate-certs.sh
        log_success "SSL certificates generated"
    else
        log_warning "Certificate generation script not found, skipping"
    fi
}

# Setup /etc/hosts
setup_hosts() {
    log_info "Checking /etc/hosts configuration..."
    
    local hosts_entries=(
        "dcc.local"
        "admin.dcc.local"
        "auth.dcc.local"
        "api.dcc.local"
        "traefik.dcc.local"
        "public.dcc.local"
        "secure.dcc.local"
    )
    
    local missing_entries=()
    
    for entry in "${hosts_entries[@]}"; do
        if ! grep -q "$entry" /etc/hosts 2>/dev/null; then
            missing_entries+=("$entry")
        fi
    done
    
    if [ ${#missing_entries[@]} -gt 0 ]; then
        log_warning "Missing /etc/hosts entries:"
        for entry in "${missing_entries[@]}"; do
            echo "  - 127.0.0.1 $entry"
        done
        echo ""
        echo "Run this command to add them:"
        echo "echo '127.0.0.1 dcc.local admin.dcc.local auth.dcc.local api.dcc.local traefik.dcc.local public.dcc.local secure.dcc.local' | sudo tee -a /etc/hosts"
        echo ""
        read -p "Add entries to /etc/hosts now? (y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            echo '127.0.0.1 dcc.local admin.dcc.local auth.dcc.local api.dcc.local traefik.dcc.local public.dcc.local secure.dcc.local' | sudo tee -a /etc/hosts
            log_success "/etc/hosts entries added"
        else
            log_warning "Skipped /etc/hosts setup - you'll need to add entries manually"
        fi
    else
        log_success "/etc/hosts is properly configured"
    fi
}

# Main setup function
main() {
    echo -e "${BLUE}"
    echo "================================================="
    echo "  Digital Citizen Charter - Development Setup"
    echo "================================================="
    echo -e "${NC}"
    
    check_prerequisites
    setup_env_files
    install_go_tools
    install_frontend_deps
    generate_certs
    setup_hosts
    
    echo ""
    log_success "🎉 Development setup complete!"
    echo ""
    echo -e "${YELLOW}📋 Next steps:${NC}"
    echo "  1. Start services:    ${BLUE}make docker-up${NC}"
    echo "  2. Setup database:    ${BLUE}make db-setup${NC}"
    echo "  3. Start development: ${BLUE}make dev${NC}"
    echo "  4. Visit:             ${BLUE}https://dcc.local${NC}"
    echo ""
    echo -e "${YELLOW}💡 Useful commands:${NC}"
    echo "  make help             # Show all available commands"
    echo "  make docker-logs      # View service logs"
    echo "  make frontend-dev     # Start frontend development"
    echo "  make admin-dev        # Start admin development"
    echo ""
}

# Run main function
main "$@"