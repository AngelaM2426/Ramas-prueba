// File: services/website-cms-service/internal/models/video_testimonial.go
package models

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// VideoTestimonial represents a testimonial video document in MongoDB.
// Note: Field names from your spec like "documento id" are converted to Go's
// idiomatic camelCase (e.g., DocumentoID) for struct fields and JSON/BSON tags.
type VideoTestimonial struct {
	ID                     primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	DocumentoID            uint64             `bson:"documentoId" json:"documentoId"`
	DocumentoIDVistaPrevia uint64             `bson:"documentoIdVistaPrevia" json:"documentoIdVistaPrevia"`
	Nombre                 string             `bson:"nombre" json:"nombre"`
	Titulo                 string             `bson:"titulo" json:"titulo"`
	Descripcion            string             `bson:"descripcion" json:"descripcion"`
	FechaPublicacion       time.Time          `bson:"fechaPublicacion" json:"fechaPublicacion"`
	Canal                  string             `bson:"canal" json:"canal"`
	NumeroReproducciones   int64              `bson:"numeroReproducciones" json:"numeroReproducciones"`
	Activo                 bool               `bson:"activo" json:"activo"`
	Enlace                 string             `bson:"enlace,omitempty" json:"enlace,omitempty"` // omitempty if it can be optional
	CreatedAt              time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt              time.Time          `bson:"updatedAt" json:"updatedAt"`
}

// Validate ensures the VideoTestimonial has the required fields.
func (v *VideoTestimonial) Validate() error {
	if v.Nombre == "" {
		return fmt.Errorf("el nombre es requerido")
	}
	if v.Titulo == "" {
		return fmt.Errorf("el título es requerido")
	}
	if v.FechaPublicacion.IsZero() {
		return fmt.Errorf("la fecha de publicación es requerida")
	}
	return nil
}
