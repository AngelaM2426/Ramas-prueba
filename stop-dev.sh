#!/bin/bash
# Sale inmediatamente si un comando falla.
set -e

echo "🛑 Deteniendo todo el entorno de desarrollo..."

# Define el comando base para no repetirlo, usando la nueva sintaxis
# <-- CAMBIO AQUÍ
COMPOSE_COMMAND="docker compose -f .devcontainer/docker-compose.yml down"

# Revisa si se pasó el argumento --clean para eliminar también los volúmenes
if [ "$1" == "--clean" ]; then
  echo "🧹 Opción --clean detectada. Se eliminarán también los volúmenes de las bases de datos (¡esto borrará todos los datos!)."
  # Ejecuta el comando 'down' con la opción --volumes para borrar los datos
  $COMPOSE_COMMAND --volumes
else
  echo "ℹ️  Los datos de las bases de datos (volúmenes) se conservarán. Para borrarlos, ejecuta: ./stop-dev.sh --clean"
  # Ejecuta el comando 'down' estándar, que preserva los volúmenes con datos
  $COMPOSE_COMMAND
fi

echo ""
echo "✅ Entorno de desarrollo detenido correctamente."
