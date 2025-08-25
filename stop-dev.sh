#!/bin/bash
# Exit immediately if a command fails.
set -e

echo "🛑 Stopping the entire development environment..."

# Define the base command to avoid repetition, using the new syntax
# <-- CHANGE HERE
COMPOSE_COMMAND="docker compose -f .devcontainer/docker-compose.yml down"

# Check if the --clean argument was passed to also remove volumes
if [ "$1" == "--clean" ]; then
  echo "🧹 --clean option detected. Database volumes will also be removed (⚠️ this will delete all data!)."
  # Run the 'down' command with the --volumes option to wipe the data
  $COMPOSE_COMMAND --volumes
else
  echo "ℹ️ Database data (volumes) will be preserved. To remove them, run: ./stop-dev.sh --clean"
  # Run the standard 'down' command, which keeps data volumes
  $COMPOSE_COMMAND
fi

echo ""
echo "✅ Development environment stopped successfully."

