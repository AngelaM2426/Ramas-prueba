package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	// Import the duckdb driver with a blank identifier
	_ "github.com/marcboeker/go-duckdb"
)

// BaseDeDatos holds the raw SQL connection that the repository needs.
var BaseDeDatos *sql.DB

// Connect establishes a connection to the DuckDB database file.
func Connect() {
	// 1. Read the database file path from the environment variables.
	rutaDB := os.Getenv("RUTA_PATO_DB")
	if rutaDB == "" {
		log.Fatal("Environment variable RUTA_PATO_DB is not set")
	}

	// 2. Ensure the directory for the database file exists.
	directorio := filepath.Dir(rutaDB)
	if err := os.MkdirAll(directorio, 0755); err != nil {
		log.Fatalf("Failed to create duckdb directory %s: %v", directorio, err)
	}

	// 3. Open the connection to the DuckDB file.
	conector, err := sql.Open("duckdb", rutaDB)
	if err != nil {
		log.Fatalf("Failed to open connection to duckdb: %v", err)
	}

	// 4. Ping the database to ensure the connection is valid.
	if err := conector.Ping(); err != nil {
		log.Fatalf("Failed to ping duckdb: %v", err)
	}

	// 5. Assign the connection to the package-level variable.
	BaseDeDatos = conector
	log.Printf("Successfully connected to DuckDB at: %s", rutaDB)
}

// Desconectar gracefully closes the DuckDB connection.
func Desconectar() error {
	if BaseDeDatos == nil {
		return nil
	}

	log.Println("Closing connection with DuckDB...")
	if err := BaseDeDatos.Close(); err != nil {
		return fmt.Errorf("failed to close duckdb connection: %w", err)
	}

	log.Println("Connection with DuckDB closed successfully.")
	return nil
}
