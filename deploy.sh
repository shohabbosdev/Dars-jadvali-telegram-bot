#!/bin/bash

# Deployment script for JBNUU Schedule Telegram Bot

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Go is installed
if ! command -v go &> /dev/null
then
    print_error "Go is not installed. Please install Go first."
    exit 1
fi

print_status "Starting deployment process..."

# Clean previous builds
print_status "Cleaning previous builds..."
rm -f jbnuu-schedule-bot

# Get dependencies
print_status "Downloading dependencies..."
go mod tidy

# Build the application
print_status "Building the application..."
go build -o jbnuu-schedule-bot

if [ $? -ne 0 ]; then
    print_error "Build failed!"
    exit 1
fi

print_status "Build successful!"

# Check if .env file exists
if [ ! -f ".env" ]; then
    print_warning ".env file not found. Please create one with your configuration."
    print_warning "Required variables: TELEGRAM_BOT_TOKEN, ADMIN_ID"
fi

# Make the binary executable
chmod +x jbnuu-schedule-bot

print_status "Deployment completed successfully!"
print_status "To run the bot, execute: ./jbnuu-schedule-bot"

# Optional: Start the bot automatically
read -p "Do you want to start the bot now? (y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]
then
    print_status "Starting the bot..."
    ./jbnuu-schedule-bot
fi