#!/bin/bash

# downsum-dev.sh - Development script for DownSum Backend

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Functions
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Generate Swagger documentation
generate_swagger() {
    print_status "Generating Swagger documentation..."
    swag init -g cmd/server/main.go
    print_status "✅ Swagger documentation updated!"
}

# Run server
run_server() {
    print_status "Starting DownSum backend server..."
    go run cmd/server/main.go cmd/server/setup.go
}

# Install development tools
install_tools() {
    print_status "Installing development tools..."
    go install github.com/swaggo/swag/cmd/swag@latest
    go install github.com/cosmtrek/air@latest
    print_status "✅ Development tools installed!"
}

# Watch for changes and regenerate docs
watch_swagger() {
    print_status "Watching for changes in Go files..."
    if ! command -v fswatch &> /dev/null; then
        print_error "fswatch not installed. Install with: brew install fswatch"
        exit 1
    fi
    
    fswatch -o cmd/ internal/ | while read; do
        generate_swagger
    done
}

# Main menu
show_help() {
    echo "DownSum Backend Development Script"
    echo ""
    echo "Usage: $0 [command]"
    echo ""
    echo "Commands:"
    echo "  swagger     Generate Swagger documentation"
    echo "  run         Run the server"
    echo "  dev         Run in development mode with auto-reload"
    echo "  watch       Watch for changes and regenerate Swagger docs"
    echo "  install     Install development tools"
    echo "  help        Show this help message"
    echo ""
}

# Main script logic
case "${1:-help}" in
    swagger)
        generate_swagger
        ;;
    run)
        run_server
        ;;
    dev)
        if ! command -v air &> /dev/null; then
            print_warning "Air not installed. Installing..."
            install_tools
        fi
        print_status "Starting development mode..."
        air
        ;;
    watch)
        watch_swagger
        ;;
    install)
        install_tools
        ;;
    help|--help|-h)
        show_help
        ;;
    *)
        print_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac
