#!/bin/bash

# ==========================================
# Digital Citizen Charter - Backup Script
# ==========================================

set -e

# Configuration
BACKUP_DIR="./backups"
DATE=$(date +%Y%m%d_%H%M%S)
CONTAINER_NAME="yb-tserver"
DB_HOST="yb-tserver-n1"
DB_PORT="5433"
DB_USER="yugabyte"
DB_NAME="dcc"

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

log_info() {
    echo -e "${YELLOW}ℹ️  $1${NC}"
}

log_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

log_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Create backup directory
mkdir -p "$BACKUP_DIR"

# Function to backup database
backup_database() {
    local backup_file="$BACKUP_DIR/dcc_database_$DATE.sql"
    
    log_info "Backing up database to $backup_file"
    
    if docker exec "$CONTAINER_NAME" /home/yugabyte/postgres/bin/pg_dump \
        -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" "$DB_NAME" > "$backup_file"; then
        
        # Compress the backup
        gzip "$backup_file"
        log_success "Database backup created: $backup_file.gz"
        echo "Size: $(du -h "$backup_file.gz" | cut -f1)"
    else
        log_error "Database backup failed"
        exit 1
    fi
}

# Function to backup configuration files
backup_config() {
    local config_backup="$BACKUP_DIR/dcc_config_$DATE.tar.gz"
    
    log_info "Backing up configuration files to $config_backup"
    
    tar -czf "$config_backup" \
        --exclude="./backups" \
        --exclude="./bin" \
        --exclude="./web/node_modules" \
        --exclude="./admin/node_modules" \
        --exclude="./web/dist" \
        --exclude="./admin/dist" \
        .env* \
        web/.env* \
        admin/.env* \
        traefik/ \
        authelia/ \
        docker-compose.yml \
        2>/dev/null || true
    
    log_success "Configuration backup created: $config_backup"
    echo "Size: $(du -h "$config_backup" | cut -f1)"
}

# Function to backup certificates
backup_certs() {
    if [ -d "./traefik/certs" ]; then
        local certs_backup="$BACKUP_DIR/dcc_certs_$DATE.tar.gz"
        
        log_info "Backing up SSL certificates to $certs_backup"
        
        tar -czf "$certs_backup" ./traefik/certs/
        log_success "Certificates backup created: $certs_backup"
        echo "Size: $(du -h "$certs_backup" | cut -f1)"
    else
        log_info "No certificates directory found, skipping"
    fi
}

# Function to cleanup old backups
cleanup_old_backups() {
    local keep_days=${1:-7}
    
    log_info "Cleaning up backups older than $keep_days days"
    
    find "$BACKUP_DIR" -type f -name "dcc_*" -mtime +$keep_days -delete 2>/dev/null || true
    
    log_success "Old backups cleaned up"
}

# Function to list backups
list_backups() {
    log_info "Available backups:"
    echo ""
    
    if [ -d "$BACKUP_DIR" ] && [ "$(ls -A "$BACKUP_DIR")" ]; then
        ls -lah "$BACKUP_DIR"/dcc_* | awk '{print $9, $5, $6, $7, $8}'
    else
        echo "No backups found"
    fi
}

# Function to restore database
restore_database() {
    local backup_file="$1"
    
    if [ -z "$backup_file" ]; then
        log_error "Please specify a backup file to restore"
        echo "Usage: $0 restore <backup_file>"
        exit 1
    fi
    
    if [ ! -f "$backup_file" ]; then
        log_error "Backup file not found: $backup_file"
        exit 1
    fi
    
    log_info "Restoring database from $backup_file"
    
    # Check if file is gzipped
    if [[ "$backup_file" == *.gz ]]; then
        zcat "$backup_file" | docker exec -i "$CONTAINER_NAME" /home/yugabyte/postgres/bin/psql \
            -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME"
    else
        cat "$backup_file" | docker exec -i "$CONTAINER_NAME" /home/yugabyte/postgres/bin/psql \
            -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME"
    fi
    
    log_success "Database restored successfully"
}

# Main function
case "${1:-backup}" in
    "backup")
        echo "🔄 Starting DCC backup process..."
        backup_database
        backup_config
        backup_certs
        cleanup_old_backups 7
        echo ""
        log_success "🎉 Backup process completed"
        ;;
    "restore")
        restore_database "$2"
        ;;
    "list")
        list_backups
        ;;
    "cleanup")
        cleanup_old_backups "${2:-7}"
        ;;
    *)
        echo "Usage: $0 {backup|restore|list|cleanup}"
        echo ""
        echo "Commands:"
        echo "  backup           - Create full backup (default)"
        echo "  restore <file>   - Restore from backup file"
        echo "  list             - List available backups"
        echo "  cleanup [days]   - Clean old backups (default: 7 days)"
        exit 1
        ;;
esac