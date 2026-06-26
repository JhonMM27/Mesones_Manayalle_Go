// Package models contiene structs compartidos/dominio del negocio.
//
// Convención: aquí van los structs que representan entidades de dominio
// que pueden ser compartidas entre paquetes.
package models

// =====================================================================
// Entidades de dominio reutilizables
// =====================================================================

// EstadoEntidad es un tipo reutilizable para representar estados comunes.
type EstadoEntidad string

const (
	EstadoActivo    EstadoEntidad = "activo"
	EstadoInactivo  EstadoEntidad = "inactivo"
	EstadoPendiente EstadoEntidad = "pendiente"
)

// =====================================================================
// Ejemplo de struct compartido
// =====================================================================

// Persona es un struct de dominio genérico (ejemplo).
type Persona struct {
	ID     int           `json:"id" db:"id"`
	Nombre string        `json:"nombre" db:"nombre" validate:"required"`
	Email  string        `json:"email" db:"email" validate:"required,email"`
	Estado EstadoEntidad `json:"estado" db:"estado"`
}
