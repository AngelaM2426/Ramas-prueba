#!/bin/bash

# Exit immediately if a command fails
set -e

# Grant vscode user permissions for Docker socket
sudo usermod -aG docker vscode
echo "postCreateCommand script finished successfully."

echo "Initializing .env files for all services..."

# --- 1. Handle all standard PostgreSQL Services ---
echo "--> Generating .env for standard PostgreSQL services..."
POSTGRES_SERVICES=(
  "admin-service"
  "document-service"
  "job-offers-service"
  "job-posting-service"
  "public-data-service"
  "user-cv-service"
  "user-service"
  "website-cms-service"
  "boilerplate-service"
)

BASE_PORT=8080
for index in "${!POSTGRES_SERVICES[@]}"; do
  SERVICE="${POSTGRES_SERVICES[$index]}"
  ENV_FILE="services/$SERVICE/.env"

  if [ -f "$ENV_FILE" ]; then
    echo "$ENV_FILE already exists — skipping"
  else
    echo "Generating $ENV_FILE"
    PORT=$((BASE_PORT + index))
    DB_HOST="postgres-$SERVICE"
    DB_NAME=$(echo "$SERVICE" | sed 's/-/_/g')
    
    cat <<EOF > "$ENV_FILE"
PORT=$PORT
DB_HOST=$DB_HOST
DB_PORT=5432
DB_USER=ape_user
DB_PASSWORD=123456
DB_NAME=$DB_NAME
EOF
  fi
done

# --- 2. Handle the special Analytics Service (DuckDB) ---
echo "--> Generating .env for special case: analytics-service..."
ANALYTICS_ENV_FILE="services/analytics-service/.env"
if [ -f "$ANALYTICS_ENV_FILE" ]; then
  echo "$ANALYTICS_ENV_FILE already exists — skipping"
else
  echo "Generating $ANALYTICS_ENV_FILE"
  # Note: The port for analytics-service is manually set here based on its position in the original full list.
  cat <<EOF > "$ANALYTICS_ENV_FILE"
PORT=8081 
RUTA_PATO_DB=data/analitica.db
RUTA_PATO_DB_TEST=data/analitica_test.db
EOF
fi

echo "✅ .env setup complete!"


# --- 3. Final setup steps ---
# Copy VSCode settings
mkdir -p .vscode
cp .devcontainer/settings.template.json .vscode/settings.json
echo "🛠️  Copied settings.template.json to .vscode/settings.json"