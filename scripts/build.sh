#!/bin/bash
# Build script for gobots binaries
# Builds only for linux + amd64 and publishes to ./binaries/gobot_<os>_<arch>

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
OUTPUT_DIR="$PROJECT_ROOT/artifacts"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${YELLOW}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[PASS]${NC} $1"
}

log_error() {
    echo -e "${RED}[FAIL]${NC} $1"
}

cd "$PROJECT_ROOT"

# Ensure output directory exists
mkdir -p "$OUTPUT_DIR"

# Build configuration (only linux + amd64)
OS="linux"
ARCH="amd64"
BINARY_NAME="gobot_${OS}_${ARCH}"

log_info "Building gobots for ${OS}/${ARCH}..."
log_info "Output binary: $OUTPUT_DIR/$BINARY_NAME"

# Build the binary
CGO_ENABLED=0 GOOS="$OS" GOARCH="$ARCH" go build \
    -ldflags="-s -w" \
    -o "$OUTPUT_DIR/$BINARY_NAME" \
    ./cmd/agent

if [ $? -eq 0 ]; then
    log_success "Binary built successfully: $OUTPUT_DIR/$BINARY_NAME"
    
    # Make it executable
    chmod +x "$OUTPUT_DIR/$BINARY_NAME"
    
    echo ""
    log_info "Build complete!"
    log_info "Location: $OUTPUT_DIR/$BINARY_NAME"
    echo ""
    log_info "Usage examples:"
    echo "  Use config file (default):      $OUTPUT_DIR/$BINARY_NAME -p \"hello\""
    echo "  Specify custom config:          $OUTPUT_DIR/$BINARY_NAME -c /path/to/config.yaml -p \"hello\""
    echo "  With explicit flags:            $OUTPUT_DIR/$BINARY_NAME -l <url> -k <key> -p \"hello\""
    echo "  Use a bot persona:              $OUTPUT_DIR/$BINARY_NAME -b ./bots/code-reviewer/bot.md -p \"Review this code...\""
    echo "  Override level (sr):            $OUTPUT_DIR/$BINARY_NAME -b ./bots/code-reviewer/bot.md -v sr -p \"...\""
else
    log_error "Failed to build binary"
    exit 1
fi
