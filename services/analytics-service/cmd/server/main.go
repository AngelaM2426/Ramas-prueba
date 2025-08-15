package main

import (
	"log"

	v1 "ape-go-services/analytics-service/internal/api/v1"
	"ape-go-services/analytics-service/internal/models"
	"ape-go-services/pkg/db"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1) Conectar a Postgres
	if _, err := db.ConnectPostgres(); err != nil {
		log.Fatal(err)
	}
	defer db.DisconnectPostgres()

	// 2) Migrar el modelo (crea tabla si no existe)
	if err := db.GetPostgres().AutoMigrate(&models.DatoDelDia{}); err != nil {
		log.Fatal(err)
	}

	// 3) Servidor HTTP
	r := gin.Default()
	v1.ConfigurarRutas(r)
	log.Println("Analytics Service escuchando en :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
