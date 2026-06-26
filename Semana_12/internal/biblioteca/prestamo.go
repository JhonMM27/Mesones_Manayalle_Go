package biblioteca

import "time"

// =====================================================================
// Struct Prestamo
// =====================================================================

// Prestamo representa el préstamo de un libro a un usuario.
type Prestamo struct {
	ID              int       `json:"id"`
	LibroID         int       `json:"libro_id"`
	UsuarioID       int       `json:"usuario_id"`
	FechaPrestamo   time.Time `json:"fecha_prestamo"`
	FechaDevolucion time.Time `json:"fecha_devolucion"`
	Devuelto        bool      `json:"devuelto"`
}

// NuevoPrestamo crea un préstamo con fecha de devolución a 14 días.
// Función constructora (patrón común en Go, no hay constructores reales).
func NuevoPrestamo(id, libroID, usuarioID int) *Prestamo {
	ahora := time.Now()
	return &Prestamo{
		ID:              id,
		LibroID:         libroID,
		UsuarioID:       usuarioID,
		FechaPrestamo:   ahora,
		FechaDevolucion: ahora.AddDate(0, 0, 14), // 2 semanas
		Devuelto:        false,
	}
}

// =====================================================================
// MÉTODOS
// =====================================================================

// EstaVencido indica si el préstamo pasó su fecha de devolución.
// Receptor de VALOR porque solo LEE.
func (p Prestamo) EstaVencido() bool {
	return !p.Devuelto && time.Now().After(p.FechaDevolucion)
}

// DiasRestantes retorna los días que faltan (o negativos si está vencido).
// Receptor de VALOR porque solo LEE.
func (p Prestamo) DiasRestantes() int {
	duracion := time.Until(p.FechaDevolucion)
	return int(duracion.Hours() / 24)
}

// MarcarDevuelto marca el préstamo como devuelto.
// Receptor de PUNTERO porque MODIFICA.
func (p *Prestamo) MarcarDevuelto() {
	p.Devuelto = true
}
