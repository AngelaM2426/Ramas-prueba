#!/bin/bash
#
# dev-status.sh (v3 - Corrected for curl)
# A comprehensive health check script for the ape-go-services development environment.
#
# This script checks:
#   1. Docker and Container Health: Verifies that Docker is running and all essential containers are healthy.
#   2. Go Microservices: Pings the health endpoint of each Go service to ensure they are running.
#   3. Configuration: Checks for the presence of necessary .env files.
#   4. Network: Ensures the custom Docker network is set up.

# --- Pretty Output Colors ---
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
RED_BOLD='\033[1;31m'
BLUE_BOLD='\033[1;34m'
NC='\033[0m' # No Color

# --- Helper Functions ---
print_header() {
    echo -e "\n${BLUE_BOLD}--- $1 ---${NC}"
}

print_success() {
    echo -e "✅ ${GREEN}$1${NC}"
}

print_warning() {
    echo -e "⚠️  ${YELLOW}$1${NC}"
}

print_error() {
    echo -e "❌ ${RED_BOLD}$1${NC}"
    # Track that at least one error occurred for the final summary.
    ERROR_COUNT=$((ERROR_COUNT + 1))
}

# Initialize error counter for the summary.
ERROR_COUNT=0

# --- Script Start ---
clear
echo -e "${BLUE_BOLD}=============================================${NC}"
echo -e "${BLUE_BOLD}  APE Go Services Development Status Check   ${NC}"
echo -e "${BLUE_BOLD}=============================================${NC}"
echo "Generated on: $(date)"

# --- 1. Docker & Container Health ---
print_header "Step 1: Checking Docker and Container Health"

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    print_error "Docker is not running. Please start the Docker daemon."
    exit 1
else
    print_success "Docker daemon is running."
fi

# Check for the main dev container and custom network
DEV_CONTAINER_NAME="ape-go-services-devcontainer-1" # Default name from docker compose
DOCKER_NETWORK="ape"

if [ "$(docker ps -q -f name=^/${DEV_CONTAINER_NAME}$)" ]; then
    print_success "Dev container '$DEV_CONTAINER_NAME' is running."
else
    print_error "Dev container '$DEV_CONTAINER_NAME' is NOT running. Run './start-dev.sh'."
fi

if [ "$(docker network ls -q -f name=^${DOCKER_NETWORK}$)" ]; then
    print_success "Docker network '$DOCKER_NETWORK' exists."
else
    print_warning "Docker network '$DOCKER_NETWORK' does not exist. It will be created by 'docker-compose up'."
fi

# Check the status of all PostgreSQL database containers
echo -e "\n${YELLOW}Checking database containers...${NC}"
POSTGRES_SERVICES=(
  "admin-service" "analytics-service" "boilerplate-service" "document-service"
  "job-offers-service" "job-posting-service" "public-data-service"
  "user-cv-service" "user-service" "website-cms-service"
)

ALL_DBS_HEALTHY=true
for service in "${POSTGRES_SERVICES[@]}"; do
    container_name="postgres-$service"
    # Note: Docker Compose v2 uses '-' as a separator.
    full_container_name="ape-go-services-postgres-${service}-1"

    if [ "$(docker ps -q -f name=${full_container_name})" ]; then
        health_status=$(docker inspect --format '{{.State.Health.Status}}' "${full_container_name}")
        if [ "$health_status" == "healthy" ]; then
            echo -e "  - ${GREEN}✓ ${container_name} is running and healthy.${NC}"
        else
            print_warning "${container_name} is running but not healthy (Status: $health_status)."
            ALL_DBS_HEALTHY=false
        fi
    else
        print_error "${container_name} container is NOT running."
        ALL_DBS_HEALTHY=false
    fi
done

if [ "$ALL_DBS_HEALTHY" = true ]; then
    print_success "All PostgreSQL containers are healthy."
fi

# --- 2. Go Microservice Status ---
print_header "Step 2: Checking Go Microservice Status"
echo "Pinging health endpoints. Services must be running inside the dev container (e.g., 'make run-all')."

if ! command -v jq &> /dev/null; then
    print_warning "jq command not found. Cannot automatically check service endpoints. Please install jq."
else
    SERVICES_JSON_FILE="docs/http-client.env.json"
    if [ -f "$SERVICES_JSON_FILE" ]; then
        service_keys=$(jq -r '.dev | keys[]' "$SERVICES_JSON_FILE")

        for key in $service_keys; do
            name_capitalized=$(echo "$key" | sed 's/baseUrl//')
            
            # A more robust way to convert CamelCase to kebab-case (e.g., UserCv -> user-cv)
            service_name_base=$(echo "$name_capitalized" | sed 's/\([a-z0-9]\)\([A-Z]\)/\1-\2/g' | tr '[:upper:]' '[:lower:]')
            service_name="${service_name_base}-service"

            url=$(jq -r ".dev.$key" "$SERVICES_JSON_FILE")
            
            # Check for .env file existence
            if [ -f "services/$service_name/.env" ]; then
                 echo -e "  - ${GREEN}✓ .env file exists for $service_name.${NC}"
            else
                 print_error ".env file is missing for $service_name. Try rebuilding the dev container."
            fi
            
            # Here we use a full GET request, not HEAD. Discard output with '-o /dev/null'.
            # And add a short timeout to prevent the script from hanging.
            
            url_for_curl=$(echo "$url" | sed 's/localhost/127.0.0.1/')
            
            if curl -s -o /dev/null --fail --max-time 3 "$url_for_curl/health"; then
                print_success "Service '$service_name' is running and healthy at $url/health"
            else
                print_error "Service '$service_name' is NOT responding at $url/health. (Is it running? Try 'make run-all' inside the container)."
            fi
        done
    else
        print_error "Cannot find '$SERVICES_JSON_FILE' to check service endpoints."
    fi
fi

# --- 3. Final Summary ---
print_header "Step 3: Final Summary"

if [ "$ERROR_COUNT" -eq 0 ]; then
    print_success "All checks passed! Your development environment appears to be healthy."
    echo -e "${YELLOW}You can now attach to the VS Code dev container and start coding.${NC}"
else
    print_error "Found $ERROR_COUNT issue(s). Please review the logs above."
    echo -e "${YELLOW}Review the error messages and take corrective action.${NC}"
fi

echo -e "${BLUE_BOLD}---------------------------------------------${NC}"
echo ""

exit $ERROR_COUNT