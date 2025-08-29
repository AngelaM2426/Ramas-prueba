#!/bin/bash
# A script to stop the development environment.

# Exit immediately if a command fails.
set -e

# --- Configuration ---
DEV_COMPOSE_FILE=".devcontainer/docker-compose.yml"

# --- Pretty Output Colors ---
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
RED_BOLD='\033[1;31m'
NC='\033[0m' # No Color

echo -e "🛑 ${YELLOW}Stopping the development environment...${NC}"

# Define the base command to avoid repetition.
COMPOSE_DOWN_CMD="docker compose -f $DEV_COMPOSE_FILE down"

# Check if the --clean argument was passed to also remove volumes.
if [ "$1" == "--clean" ]; then
  echo -e "${RED_BOLD}🧹 WARNING: --clean option detected!${NC}"
  echo -e "${RED_BOLD}   This will permanently delete all database data in the volumes.${NC}"
  
  # Run the 'down' command with the --volumes option to wipe the data.
  $COMPOSE_DOWN_CMD --volumes
else
  echo -e "ℹ️ ${GREEN}Database data (volumes) will be preserved.${NC}"
  echo -e "   To remove all data, run: ${YELLOW}./stop-dev.sh --clean${NC}"
  
  # Run the standard 'down' command, which keeps data volumes.
  $COMPOSE_DOWN_CMD
fi

echo ""
echo -e "✅ ${GREEN}Development environment stopped successfully.${NC}"