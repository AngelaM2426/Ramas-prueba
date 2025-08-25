#!/bin/bash
# Exit immediately if a command fails.
set -e

echo "🚀 Starting all development containers (Databases, Redis...)"
# Starts all the services defined in docker-compose.yml in detached mode (-d).
# The --build flag ensures the devcontainer image is rebuilt if you change the Dockerfile.
docker compose -f .devcontainer/docker-compose.yml up --build -d

echo ""
echo "✅ All infrastructure containers are up and running."
echo ""

echo "🚀 Starting all Go microservices inside the devcontainer..."
# Runs the existing 'run_all_services.sh' script inside the 'devcontainer'.
docker compose -f .devcontainer/docker-compose.yml exec devcontainer /bin/bash -c "scripts/run_all_services.sh"

echo ""
echo "✅ All set! The development environment is fully operational."
echo "➡️ You can now connect VS Code to the container with 'Dev Containers: Attach to Running Container...'."
echo "➡️ To view the service logs in real time, run: docker compose -f .devcontainer/docker-compose.yml logs -f"
echo "➡️ To stop the entire environment, run: ./stop-dev.sh"
