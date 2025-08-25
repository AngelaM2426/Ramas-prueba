#!/bin/bash
# Sale inmediatamente si un comando falla.
set -e

echo "🚀 Iniciando todos los contenedores de desarrollo (Bases de datos, Redis...)"
# Levanta todos los servicios definidos en docker-compose.yml en segundo plano (-d).
# La bandera --build asegura que la imagen del devcontainer se reconstruya si cambias el Dockerfile.
# <-- CAMBIO AQUÍ
docker compose -f .devcontainer/docker-compose.yml up --build -d

echo ""
echo "✅ Todos los contenedores de infraestructura están listos y ejecutándose."
echo ""

echo "🚀 Iniciando todos los microservicios de Go dentro del devcontainer..."
# Ejecuta tu script existente 'run_all_services.sh' dentro del contenedor 'devcontainer'.
# <-- CAMBIO AQUÍ
docker compose -f .devcontainer/docker-compose.yml exec devcontainer /bin/bash -c "scripts/run_all_services.sh"

echo ""
echo "✅ ¡Todo listo! El entorno de desarrollo está completamente operativo."
echo "➡️ Ahora puedes conectar VS Code al contenedor con 'Dev Containers: Attach to Running Container...'."
echo "➡️ Para ver los logs de los servicios en tiempo real, ejecuta: docker compose -f .devcontainer/docker-compose.yml logs -f"
echo "➡️ Para detener todo el entorno, ejecuta: ./stop-dev.sh"
