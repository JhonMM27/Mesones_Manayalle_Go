// Package main - Ejemplo 03: RECEPTORES (valor vs puntero)
//
// Ejecutar: go run ./examples/03_receptores
//
// Conceptos demostrados:
//   - Sintaxis de receptores (valor vs puntero)
//   - Cuándo usar receptor de valor
//   - Cuándo usar receptor de puntero
//   - Diferencias en memoria (copia vs referencia)
//   - Mutabilidad y side effects
//   - Conversiones automáticas de Go
package main

import "fmt"

// =====================================================================
// Struct Rectangle con métodos
// =====================================================================

type Rectangle struct {
	Width, Height int
}

// Receptor de VALOR: recibe una copia.
// Útil cuando solo LEE el valor, no lo modifica.
func (r Rectangle) Area() int {
	return r.Width * r.Height
}

// Receptor de PUNTERO: recibe referencia.
// Permite MODIFICAR el struct original.
func (r *Rectangle) Scale(factor int) {
	r.Width *= factor
	r.Height *= factor
}

// =====================================================================
// Struct Contador para demostrar mutabilidad
// =====================================================================

type Contador struct {
	valor int
	logs  []string
}

// Receptor de VALOR: NO modifica el original
func (c Contador) IncrementarCopia() {
	c.valor++
	c.logs = append(c.logs, "incrementado")
	// Estos cambios solo afectan la copia local
}

// Receptor de PUNTERO: SÍ modifica el original
func (c *Contador) IncrementarOriginal() {
	c.valor++
	c.logs = append(c.logs, "incrementado")
	// Estos cambios afectan el struct original
}

// =====================================================================
// Struct con struct grande (demuestra eficiencia)
// =====================================================================

type DatosGrandes struct {
	nombre string
	id     int
	data   [1000000]byte // 1MB
}

func (d DatosGrandes) ProcesarDatos() { // ❌ INEFICIENTE: copia 1MB en cada llamada
	fmt.Printf("Procesando (valor): %s\n", d.nombre)
}

func (d *DatosGrandes) ProcesarDatosPtr() { // ✅ EFICIENTE: solo 8 bytes (dirección)
	fmt.Printf("Procesando (puntero): %s\n", d.nombre)
}

// =====================================================================
// Struct para demostrar conversiones automáticas
// =====================================================================

type Usuario struct {
	nombre string
}

func (u Usuario) MetodoValor() string {
	return u.nombre
}

func (u *Usuario) MetodoPuntero() {
	u.nombre = "modificado"
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║  EJEMPLO 03: RECEPTORES             ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// =====================================================================
	// 1. Sintaxis básica: Receptor de valor vs puntero
	// =====================================================================
	fmt.Println("\n--- 1. Receptor de valor vs puntero ---")

	rect := Rectangle{Width: 10, Height: 5}
	fmt.Printf("Original: %+v\n", rect)

	// Llamar método con receptor de valor
	area := rect.Area()
	fmt.Printf("Área (valor): %d\n", area)

	// Llamar método con receptor de puntero
	rect.Scale(2)
	fmt.Printf("Después de Scale(2): %+v\n", rect)

	// =====================================================================
	// 2. Comportamiento en memoria
	// =====================================================================
	fmt.Println("\n--- 2. Comportamiento en memoria ---")

	d := DatosGrandes{nombre: "BigData", id: 1}
	d.ProcesarDatos()     // copia 1MB
	d.ProcesarDatosPtr()  // solo pasa la dirección

	// =====================================================================
	// 3. Mutabilidad y side effects
	// =====================================================================
	fmt.Println("\n--- 3. Mutabilidad y side effects ---")

	contador := Contador{valor: 0, logs: []string{}}
	fmt.Printf("Inicial: valor=%d, logs=%v\n", contador.valor, contador.logs)

	contador.IncrementarCopia()
	fmt.Printf("Después de IncrementarCopia: valor=%d (sin cambios)\n", contador.valor)

	contador.IncrementarOriginal()
	fmt.Printf("Después de IncrementarOriginal: valor=%d (modificado)\n", contador.valor)
	fmt.Printf("Logs: %v\n", contador.logs)

	// =====================================================================
	// 4. Conversiones automáticas de Go
	// =====================================================================
	fmt.Println("\n--- 4. Conversiones automáticas de Go ---")

	// Con valor
	u := Usuario{nombre: "Juan"}
	fmt.Printf("u.MetodoValor() = %s (directo)\n", u.MetodoValor())
	u.MetodoPuntero() // Go convierte automáticamente a &u
	fmt.Printf("Después de u.MetodoPuntero(): nombre=%s\n", u.nombre)

	// Con puntero
	ptr := &Usuario{nombre: "María"}
	fmt.Printf("ptr.MetodoValor() = %s (Go desreferencia automáticamente)\n", ptr.MetodoValor())
	ptr.MetodoPuntero() // directo
	fmt.Printf("Después de ptr.MetodoPuntero(): nombre=%s\n", ptr.nombre)

	// =====================================================================
	// 5. Anatomía de un receptor
	// =====================================================================
	fmt.Println("\n--- 5. Anatomía de un receptor ---")
	fmt.Println("Sintaxis: func (receptor Tipo) NombreMetodo() retorno { ... }")
	fmt.Println("")
	fmt.Println("Ejemplos:")
	fmt.Println("  func (u Usuario)    Leer()  string  // receptor de valor")
	fmt.Println("  func (u *Usuario) Escribir() error   // receptor de puntero")

	fmt.Println("\n✓ Ejemplo completado")
}
