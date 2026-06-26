// Package biblioteca contiene toda la lógica de negocio del sistema de biblioteca.
//
// Este paquete demuestra:
//   - Definición de structs con tags JSON
//   - Métodos con receptor de VALOR (solo lectura)
//   - Métodos con receptor de PUNTERO (modifican el estado)
//   - Structs anónimos
package biblioteca

import "fmt"

// =====================================================================
// Struct básico con tags (útil para JSON, validaciones, ORM, etc.)
// =====================================================================

// Libro representa un libro en la biblioteca.
type Libro struct {
	ID       int    `json:"id"`
	Titulo   string `json:"titulo"`
	Autor    string `json:"autor"`
	ISBN     string `json:"isbn"`
	Paginas  int    `json:"paginas"`
	Prestado bool   `json:"prestado"`
}

// =====================================================================
// Struct con tags para base de datos (ejemplo complementario)
// =====================================================================

// Producto es un struct con tag `db` (útil para SQL, por ejemplo).
type Producto struct {
	ID     int     `json:"id" db:"product_id"`
	Nombre string  `json:"nombre" db:"nombre" validate:"required"`
	Precio float64 `json:"precio" db:"precio" validate:"min=0"`
}

// =====================================================================
// FORMAS DE INICIALIZACIÓN
// =====================================================================
//
//	var l1 Libro                         // valores cero
//	l2 := Libro{ID:1, Titulo:"X", ...}   // valores específicos
//	l3 := Libro{Titulo:"X", Autor:"Y"}   // parcial (resto = cero)
//	l4 := &Libro{ID:2, Nombre:"P"}       // puntero (más eficiente)
//

// =====================================================================
// MÉTODOS CON RECEPTOR DE VALOR  (no modifican el struct)
// =====================================================================

// ObtenerInfo retorna información básica del libro.
// Usa receptor de VALOR porque solo LEE datos.
func (l Libro) ObtenerInfo() string {
	estado := "Disponible"
	if l.Prestado {
		estado = "Prestado"
	}
	return fmt.Sprintf("[%d] %s por %s - %s", l.ID, l.Titulo, l.Autor, estado)
}

// EsPrestable verifica si el libro se puede prestar.
// Usa receptor de VALOR porque solo LEE.
func (l Libro) EsPrestable() bool {
	return !l.Prestado && l.Paginas > 0
}

// EsLibroGrande determina si el libro es extenso.
// Usa receptor de VALOR porque solo LEE.
func (l Libro) EsLibroGrande() bool {
	return l.Paginas > 300
}

// =====================================================================
// MÉTODOS CON RECEPTOR DE PUNTERO  (sí modifican el struct)
// =====================================================================

// Prestar marca el libro como prestado.
// Usa receptor de PUNTERO porque MODIFICA el estado.
func (l *Libro) Prestar() error {
	if l.Prestado {
		return fmt.Errorf("el libro '%s' ya está prestado", l.Titulo)
	}
	if l.Paginas <= 0 {
		return fmt.Errorf("el libro '%s' no es válido (páginas=%d)", l.Titulo, l.Paginas)
	}
	l.Prestado = true
	return nil
}

// Devolver marca el libro como devuelto.
// Usa receptor de PUNTERO porque MODIFICA el estado.
func (l *Libro) Devolver() error {
	if !l.Prestado {
		return fmt.Errorf("el libro '%s' no está prestado", l.Titulo)
	}
	l.Prestado = false
	return nil
}

// ActualizarInfo permite actualizar información del libro.
// Usa receptor de PUNTERO porque MODIFICA el estado.
func (l *Libro) ActualizarInfo(titulo, autor string, paginas int) error {
	if titulo == "" || autor == "" {
		return fmt.Errorf("título y autor no pueden estar vacíos")
	}
	if paginas <= 0 {
		return fmt.Errorf("número de páginas debe ser positivo")
	}
	l.Titulo = titulo
	l.Autor = autor
	l.Paginas = paginas
	return nil
}
