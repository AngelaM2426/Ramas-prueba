//go:build integration

package repositories

import (
	db_interna "ape-go-services/analytics-service/internal/db"
	"ape-go-services/analytics-service/internal/models"
	"log"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
	"github.com/zeebo/assert"
)

// RepositorioAnaliticaIntegrationSuite defines the test suite for integration tests.
type RepositorioAnaliticaIntegrationSuite struct {
	suite.Suite
	repo *RepositorioAnalitica
}

// SetupSuite runs once before the tests in the suite are run.
func (s *RepositorioAnaliticaIntegrationSuite) SetupSuite() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatalf("Error loading .env file for integration tests: %v", err)
	}

	testDBPath := os.Getenv("RUTA_PATO_DB_TEST")
	s.Require().NotEmpty(testDBPath, "RUTA_PATO_DB_TEST must be set in .env")
	os.Setenv("RUTA_PATO_DB", testDBPath)

	db_interna.Connect()
	s.Require().NotNil(db_interna.BaseDeDatos, "Database connection should not be nil")

	s.repo = NuevoRepositorioAnalitica()
	log.Println("Test database connection established.")
}

// TearDownSuite runs once after all the tests in the suite have been run.
func (s *RepositorioAnaliticaIntegrationSuite) TearDownSuite() {
	db_interna.Desconectar()

	testDBPath := os.Getenv("RUTA_PATO_DB_TEST")
	if err := os.Remove(testDBPath); err != nil {
		log.Printf("Warning: failed to delete test database file %s: %v", testDBPath, err)
	}
	log.Println("Test database connection closed and file removed.")
}

// SetupTest runs before each test.
func (s *RepositorioAnaliticaIntegrationSuite) SetupTest() {
	// Drop the table to ensure a clean state
	_, err := db_interna.BaseDeDatos.Exec("DROP TABLE IF EXISTS datos_del_dia")
	s.Require().NoError(err, "Failed to drop table")

	// Create a simple table. We will control the IDs ourselves.
	createTableSQL := `
	CREATE TABLE datos_del_dia (
		id INTEGER PRIMARY KEY,
		nombre VARCHAR(255),
		valor TEXT,
		timestamp TIMESTAMP
	);`
	_, err = db_interna.BaseDeDatos.Exec(createTableSQL)
	s.Require().NoError(err, "Failed to create table")

	// Seed the table with test data, now including an explicit ID.
	now := time.Now()
	testData := []models.DatoDelDia{
		{ID: 1, Nombre: "ofertas", Valor: "Oferta A publicada", Timestamp: now.Add(-2 * time.Hour)},
		{ID: 2, Nombre: "usuarios", Valor: "Usuario nuevo registrado", Timestamp: now.Add(-1 * time.Hour)},
		{ID: 3, Nombre: "ofertas", Valor: "Oferta B publicada (la más reciente)", Timestamp: now}, // This is the latest one
	}

	for _, data := range testData {
		// IMPORTANT: We now include 'id' in the INSERT statement.
		_, err := db_interna.BaseDeDatos.Exec(
			"INSERT INTO datos_del_dia (id, nombre, valor, timestamp) VALUES (?, ?, ?, ?)",
			data.ID, data.Nombre, data.Valor, data.Timestamp,
		)
		s.Require().NoError(err, "Failed to seed data row")
	}
}

// TestRepositorioAnaliticaIntegrationSuite runs the test suite.
func TestRepositorioAnaliticaIntegrationSuite(t *testing.T) {
	suite.Run(t, new(RepositorioAnaliticaIntegrationSuite))
}

// --- Test Cases ---

func (s *RepositorioAnaliticaIntegrationSuite) TestObtenerMasReciente_EncuentraDato() {
	t := s.T()
	dato, err := s.repo.ObtenerMasReciente()
	assert.NoError(t, err)
	assert.NotNil(t, dato)
	assert.Equal(t, "Oferta B publicada (la más reciente)", dato.Valor)
	assert.Equal(t, "ofertas", dato.Nombre)
}

func (s *RepositorioAnaliticaIntegrationSuite) TestObtenerMasReciente_NoEncuentraDato() {
	t := s.T()
	_, err := db_interna.BaseDeDatos.Exec("DELETE FROM datos_del_dia")
	s.Require().NoError(err)
	dato, err := s.repo.ObtenerMasReciente()
	assert.NoError(t, err)
	assert.Nil(t, dato)
}
