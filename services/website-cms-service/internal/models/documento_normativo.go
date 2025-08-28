// File: services/website-cms-service/internal/models/visualizacion_descarga.go
package models

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DocumentoNormativo represents a news document in MongoDB, following the user story.
type DocumentoNormativo struct {
	ID     primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Titulo string             `bson:"titulo" json:"titulo"`
	// DescripcionAbreviada is a short descriptive text, longer than the title
	// but much shorter than the full text.
	DescripcionAbreviada string `bson:"descripcionAbreviada" json:"descripcionAbreviada"`
	// TextoCompleto stores the full, detailed content of the news article.
	TextoCompleto string `bson:"textoCompleto,omitempty" json:"textoCompleto,omitempty"`
	// DocumentoId stores the numeric ID of a related image or video in an object store.
	DocumentoId uint64 `bson:"documentoId,omitempty" json:"documentoId,omitempty"`
	// Link to an external article related or intended to expand the new.
	Enlace             string    `bson:"enlace" json:"enlace"`
	ImagenUrl          string    `bson:"imagenUrl" json:"imagenUrl"`
	Publicado          bool      `bson:"publicado" json:"publicado"`
	FechaActualizacion time.Time `bson:"fechaNoticia" json:"fechaActualizacion"`
	FechaExpiracion    time.Time `bson:"fechaExpiracion" json:"fechaExpiracion"`
	CreatedAt          time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt          time.Time `bson:"updatedAt" json:"updatedAt"`
}

// Validate ensures the Noticia has the required fields.
func (n *DocumentoNormativo) Validate() error {
	if n.Titulo == "" {
		return fmt.Errorf("el título es requerido")
	}
	if n.DescripcionAbreviada == "" {
		return fmt.Errorf("la descripción abreviada es requerida")
	}
	// Note: TextoCompleto and DocumentoId are not validated as required here.
	if n.Enlace == "" {
		return fmt.Errorf("el enlace es requerido")
	}
	if n.FechaActualizacion.IsZero() {
		return fmt.Errorf("la fecha de la noticia es requerida")
	}
	if n.FechaExpiracion.IsZero() {
		return fmt.Errorf("la fecha de expiración es requerida")
	}
	return nil
}
