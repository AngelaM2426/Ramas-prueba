package main

import (
	v1 "ape-go-services/analytics-service/internal/api/v1"
	db_interna "ape-go-services/analytics-service/internal/db"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"


	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, continuing with system env vars")
	}

	// Connect to the database. This now calls our new DuckDB connector.
	db_interna.Connect()

	// Set up the graceful shutdown mechanism.
	configurarCierreControlado()

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8081"
	}

	enrutador := gin.New()
	enrutador.Use(gin.Logger())
	enrutador.Use(gin.Recovery())

	err := enrutador.SetTrustedProxies(nil)
	if err != nil {
		log.Fatalf("Error setting trusted proxies: %v", err)
	}

	enrutador.GET("/health", func(c *gin.Context) {
		estadoDB := "ok"
		if err := db_interna.BaseDeDatos.Ping(); err != nil {
			estadoDB = "error"
		}
		c.JSON(http.StatusOK, gin.H{
			"estado":               "ok",
			"estado_base_de_datos": estadoDB,
		})
	})

	// Configure the API routes.
	v1.ConfigurarRutas(enrutador)

	log.Printf("Iniciando analytics-service en el puerto %s...\n", puerto)
	err = enrutador.Run(":" + puerto)
	if err != nil {
		log.Fatal("Fallo al iniciar el servidor:", err)
	}
}

func configurarCierreControlado() {
	canal := make(chan os.Signal, 1)
	signal.Notify(canal, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-canal
		log.Println("Shutdown signal received. Shutting down gracefully...")
		if err := db_interna.Desconectar(); err != nil {
			log.Printf("Error disconnecting from the database: %v", err)
		}
		log.Println("All connections closed. Exiting application.")
		os.Exit(0)
	}()

}
