#!/bin/bash
set -euo pipefail

# Build script for cb-mpc C++ library
# Usage: ./scripts/build_cpp.sh [Debug|Test|Release]

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
CB_MPC_DIR="$REPO_ROOT/third_party/cb-mpc"

BUILD_TYPE="${1:-Release}"
CBMPC_OPENSSL_ROOT="${CBMPC_OPENSSL_ROOT:-/usr/local/opt/openssl@3.6.1}"
export CBMPC_OPENSSL_ROOT

echo "Building cb-mpc C++ library (BUILD_TYPE=$BUILD_TYPE)..."

cd "$CB_MPC_DIR"

# Initialize submodules if needed
if [ ! -f "vendors/secp256k1/include/secp256k1.h" ]; then
    echo "Initializing submodules..."
    git submodule update --init --recursive
fi

# Build OpenSSL if missing (cb-mpc default expects 3.6.1 layout).
OPENSSL_MARKER="$CBMPC_OPENSSL_ROOT/.built-by-mpc-wallet"
if [ ! -f "$CBMPC_OPENSSL_ROOT/lib/libcrypto.a" ] && [ ! -f "$CBMPC_OPENSSL_ROOT/lib64/libcrypto.a" ] && [ ! -f "$OPENSSL_MARKER" ]; then
    echo "OpenSSL static library not found at $CBMPC_OPENSSL_ROOT, building..."
    if [[ "${OSTYPE:-}" == "darwin"* ]]; then
        if [[ $(uname -m) == "arm64" ]]; then
            bash "$REPO_ROOT/scripts/openssl/build-static-openssl-macos-m1.sh"
        else
            bash "$REPO_ROOT/scripts/openssl/build-static-openssl-macos.sh"
        fi
    elif [[ "${OSTYPE:-linux-gnu}" == "linux-gnu"* || "${OSTYPE:-}" == "linux"* ]]; then
        bash "$REPO_ROOT/scripts/openssl/build-static-openssl-linux.sh"
    fi
    touch "$OPENSSL_MARKER" || true
fi

# Build cb-mpc library
echo "Building cb-mpc library..."
# Use build-no-test to skip heavy gtest/benchmark compilation (only the core lib + public headers are needed for CGO)
BUILD_TYPE="$BUILD_TYPE" make build-no-test || BUILD_TYPE="$BUILD_TYPE" make build

# Install public headers + library for FFI/CGO consumers.
echo "Installing cb-mpc public artifacts..."
bash scripts/install.sh --mode public --build-type "$BUILD_TYPE"

echo "cb-mpc public install ready at $CB_MPC_DIR/build/install/public"
