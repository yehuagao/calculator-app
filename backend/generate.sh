#!/bin/bash
set -e

# Generate Go code from protobuf definitions
echo "Generating Go protobuf code..."

# Create gen directory
mkdir -p gen

# Generate protobuf and connect-go code
buf generate

echo "Code generation completed successfully!"
