//go:build integration

package repositories

import (
	"ape-go-services/pkg/db"
	// We no longer need the internalDB import for this test
	"ape-go-services/boilerplate-service/internal/models"
	"log"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

type WidgetRepositoryIntegrationSuite struct {
	suite.Suite
	db   *gorm.DB
	repo WidgetRepositoryInterface
}

func (s *WidgetRepositoryIntegrationSuite) SetupSuite() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Fatalf("Error loading .env file for integration tests: %v", err)
	}

	os.Setenv("DB_HOST", os.Getenv("TEST_DB_HOST"))
	os.Setenv("DB_PORT", os.Getenv("TEST_DB_PORT"))
	os.Setenv("DB_USER", os.Getenv("TEST_DB_USER"))
	os.Setenv("DB_PASSWORD", os.Getenv("TEST_DB_PASSWORD"))
	os.Setenv("DB_NAME", os.Getenv("TEST_DB_NAME"))

	conn, err := db.Connect()
	s.Require().NoError(err, "Failed to connect to external test database")
	s.db = conn

	// ======================================================================
	// === THIS IS THE KEY FIX ===
	// Pass the test-specific database connection DIRECTLY to the constructor.
	// This ensures the repository uses the exact same connection handle
	// that we use for migrating the schema in SetupTest.
	s.repo = NewWidgetRepository(s.db)
	// ======================================================================

	log.Println("PostgreSQL test database connection established for WidgetRepository suite.")
}

func (s *WidgetRepositoryIntegrationSuite) TearDownSuite() {
	if s.db != nil {
		sqlDB, _ := s.db.DB()
		sqlDB.Close()
	}
	log.Println("PostgreSQL test database connection closed.")
}

func (s *WidgetRepositoryIntegrationSuite) SetupTest() {
	s.Require().NoError(s.db.Migrator().DropTable(&models.Widget{}), "failed to drop table")
	s.Require().NoError(s.db.AutoMigrate(&models.Widget{}), "failed to migrate widget table")
}

func TestWidgetRepositoryIntegrationSuite(t *testing.T) {
	suite.Run(t, new(WidgetRepositoryIntegrationSuite))
}

// --- Test Cases (No changes needed below this line) ---
func (s *WidgetRepositoryIntegrationSuite) TestCreateAndFindByID() {
	widget := &models.Widget{Name: "Super Widget", Description: "It's super."}
	err := s.repo.Create(widget)
	s.Require().NoError(err)
	s.Require().NotZero(widget.ID)
	found, err := s.repo.FindByID(widget.ID)
	s.Require().NoError(err)
	s.Equal("Super Widget", found.Name)
}

func (s *WidgetRepositoryIntegrationSuite) TestGetAll() {
	s.repo.Create(&models.Widget{Name: "Widget A"})
	s.repo.Create(&models.Widget{Name: "Widget B"})
	all, err := s.repo.GetAll()
	s.Require().NoError(err)
	s.Len(all, 2)
}

func (s *WidgetRepositoryIntegrationSuite) TestUpdate() {
	widget := &models.Widget{Name: "Old Name"}
	s.repo.Create(widget)
	widget.Name = "New Name"
	err := s.repo.Update(widget)
	s.Require().NoError(err)
	found, _ := s.repo.FindByID(widget.ID)
	s.Equal("New Name", found.Name)
}

func (s *WidgetRepositoryIntegrationSuite) TestDelete() {
	widget := &models.Widget{Name: "To Delete"}
	s.repo.Create(widget)
	widgetID := widget.ID
	err := s.repo.Delete(widgetID)
	s.Require().NoError(err)
	_, err = s.repo.FindByID(widgetID)
	s.Error(err)
	s.ErrorIs(err, gorm.ErrRecordNotFound)
	var deletedWidget models.Widget
	s.db.Unscoped().First(&deletedWidget, widgetID)
	s.NotNil(deletedWidget.DeletedAt)
}
