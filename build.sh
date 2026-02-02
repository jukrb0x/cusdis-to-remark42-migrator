#!/bin/bash

echo "Building Cusdis to Remark42 Migration Tool..."

# Download dependencies
echo "Downloading dependencies..."
go mod download

# Build for current platform
echo "Building for current platform..."
go build -o cusdis-to-remark42-migrator .

if [ $? -eq 0 ]; then
    echo "Build successful! Executable: ./cusdis-to-remark42-migrator"
else
    echo "Build failed!"
    exit 1
fi
