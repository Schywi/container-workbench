#!/bin/bash
set -e

echo "Initialising Test Database..."

# Ensure we are in the project root
cd "$(dirname "$0")/.."

# Set Environment
export MIX_ENV=test

# Drop the database (if it exists)
echo "Dropping existing test database..."
mix ecto.drop

# Create the database
echo "Creating new test database..."
mix ecto.create

# Run Migrations
echo "Running migrations..."
mix ecto.migrate

echo "Test Database Setup Complete."
