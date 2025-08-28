// File: services/website-cms-service/internal/models/evento.go
package models

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Event represents an event stored in MongoDB.
type Evento struct {
	ID          primitive.ObjectID `json:"id,omitempty"     bson:"_id,omitempty"` // MongoDB document ID
	Ciudad      string             `json:"ciudad"           bson:"ciudad"`        // Ciudad donde se realiza el evento
	Titulo      string             `json:"titulo"           bson:"titulo"`        // Título del evento
	Descripcion string             `json:"descripcion"      bson:"descripcion"`   // Descripción detallada
	FechaInicio time.Time          `json:"fecha_inicio"     bson:"fecha_inicio"`  // Fecha y hora de inicio
	FechaFin    time.Time          `json:"fecha_fin"        bson:"fecha_fin"`     // Fecha y hora de finalización
	Direccion   string             `json:"direccion"        bson:"direccion"`     // Dirección completa
	Activo      bool               `json:"activo"           bson:"activo"`        // Indica si el evento se puede mostrar
}

func (n *Evento) Validate() error {
	if n.Ciudad == "" {
		return fmt.Errorf("ciudad es requerida")
	}
	if n.Titulo == "" {
		return fmt.Errorf("el titulo es requerido")
	}
	if n.Descripcion == "" {
		return fmt.Errorf("la descripcion es requerida")
	}
	if n.FechaInicio.IsZero() {
		return fmt.Errorf("la fecha de inicio es requerida")
	}
	if n.Direccion == "" {
		return fmt.Errorf("la direccion es requerida")
	}
	return nil
}
