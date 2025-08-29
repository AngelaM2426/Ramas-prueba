#!/bin/bash
# A robust script to start the entire development environment.

# Exit immediately if a command fails.
set -e

# --- Configuration ---
# Use a variable for the compose file to make it easily configurable.
DEV_COMPOSE_FILE=".devcontainer/docker-compose.yml"

# --- Pretty Output Colors ---
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# --- Pre-flight Checks ---
echo -e "${YELLOW}Performing pre-flight checks...${NC}"

# 1. Check if Docker is running
if ! docker info > /dev/null 2>&1; then
  echo -e "🔴 ${RED}Error: Docker is not running.${NC}"
  echo "Please start the Docker daemon and try again."
  exit 1
fi

echo -e "${GREEN}✅ Docker is running.${NC}"
echo ""

# --- Main Logic ---
echo -e "🚀 ${GREEN}Starting all development containers (Databases, Redis...)${NC}"
echo "This may take a few minutes on the first run..."

# Starts all services defined in the devcontainer compose file in detached mode (-d).
# The --build flag ensures the devcontainer image is rebuilt if you change the Dockerfile.
docker compose -f "$DEV_COMPOSE_FILE" up --build -d

echo ""
echo -e "✅ ${GREEN}All infrastructure containers are up and running.${NC}"
echo ""
echo -e "--- 🎉 ${GREEN}Your development environment is ready!${NC} ---"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo -e "1. Open the Command Palette in VS Code (Ctrl+Shift+P)."
# --- FIX WAS HERE --- vvv
echo -e "2. Run the command: ${GREEN}'Dev Containers: Attach to Running Container...'${NC}"
echo -e "3. Select the container named ${GREEN}'ape-go-services'${NC} from the list."
# --- FIX WAS HERE --- ^^^
echo ""
echo "Once inside the container's terminal, you can manage your services:"
echo -e "   - To start all Go microservices, run: ${YELLOW}make run-all${NC}"
echo -e "   - To start a single service, run:    ${YELLOW}make run-service name=<service-name>${NC}"
echo ""
echo "To view container logs from your host machine, run:"
echo -e "   ${YELLOW}docker compose -f $DEV_COMPOSE_FILE logs -f${NC}"
echo ""
echo "To stop the entire environment, run:"
echo -e "   ${YELLOW}./stop-dev.sh${NC}"