// Package main - Ejemplo 04: INTERFACES
//
// Ejecutar: go run ./examples/04_interfaces
//
// Conceptos demostrados:
//   - Definición de interfaces
//   - Implementación implícita (duck typing)
//   - Polimorfismo
//   - Interfaces compuestas
//   - Type assertions
//   - Type switches
package main

import "fmt"

// =====================================================================
// Definición de interfaces
// =====================================================================

// Shape es una interfaz que define el "contrato" para figuras geométricas.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// =====================================================================
// Implementaciones concretas (no necesitan declarar "implements Shape")
// =====================================================================

// Rect implementa Shape implícitamente.
type Rect struct {
	Width, Height float64
}

func (r Rect) Area() float64 {
	return r.Width * r.Height
}

func (r Rect) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Circle implementa Shape implícitamente.
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * 3.14159 * c.Radius
}

// Triangle implementa Shape implícitamente.
type Triangle struct {
	Base, Height float64
}

func (t Triangle) Area() float64 {
	return (t.Base * t.Height) / 2
}

func (t Triangle) Perimeter() float64 {
	// Asumiendo triángulo equilátero
	return 3 * t.Base
}

// =====================================================================
// Interfaces compuestas
// =====================================================================

// Describible añade descripción.
type Describible interface {
	Descripcion() string
}

// ShapeCompleto combina Shape + Describible.
type ShapeCompleto interface {
	Shape
	Describible
}

// =====================================================================
// Struct que implementa múltiples interfaces
// =====================================================================

type RectConDescripcion struct {
	Rect
	Nombre string
}

func (rd RectConDescripcion) Descripcion() string {
	return fmt.Sprintf("Rectángulo '%s' de %.0fx%.0f", rd.Nombre, rd.Width, rd.Height)
}

// =====================================================================
// Interfaces más avanzadas
// =====================================================================

// Notificador interfaz mínima de envío.
type Notificador interface {
	Enviar(mensaje string) error
}

// Validador valida el mensaje antes de enviar.
type Validador interface {
	Validar(mensaje string) error
}

// Logger registra eventos.
type Logger interface {
	Log(msg string)
}

// NotificadorAvanzado combina los tres.
type NotificadorAvanzado interface {
	Notificador
	Validador
	Logger
}

// EmailAvanzado implementa NotificadorAvanzado.
type EmailAvanzado struct {
	Dir string
}

func (e EmailAvanzado) Enviar(mensaje string) error {
	fmt.Printf("📧 Email a %s: %s\n", e.Dir, mensaje)
	return nil
}

func (e EmailAvanzado) Validar(mensaje string) error {
	if len(mensaje) == 0 {
		return fmt.Errorf("mensaje vacío")
	}
	return nil
}

func (e EmailAvanzado) Log(msg string) {
	fmt.Printf("📧 [LOG] %s\n", msg)
}

// SMSimple solo implementa Notificador (implementación mínima).
type SMSimple struct {
	Numero string
}

func (s SMSimple) Enviar(mensaje string) error {
	fmt.Printf("📱 SMS a %s: %s\n", s.Numero, mensaje)
	return nil
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║  EJEMPLO 04: INTERFACES             ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// =====================================================================
	// 1. Polimorfismo básico
	// =====================================================================
	fmt.Println("\n--- 1. Polimorfismo básico ---")

	shapes := []Shape{
		Rect{Width: 5, Height: 4},
		Circle{Radius: 3},
		Triangle{Base: 4, Height: 3},
	}

	for _, s := range shapes {
		fmt.Printf("%T - Área: %.2f, Perímetro: %.2f\n", s, s.Area(), s.Perimeter())
	}

	// =====================================================================
	// 2. Verificar tipo y usar type assertion
	// =====================================================================
	fmt.Println("\n--- 2. Type assertions ---")

	for _, s := range shapes {
		// Type assertion simple: extraer el tipo concreto
		switch v := s.(type) {
		case Rect:
			fmt.Printf("Es un Rect de %.0fx%.0f\n", v.Width, v.Height)
		case Circle:
			fmt.Printf("Es un Circle de radio %.0f\n", v.Radius)
		case Triangle:
			fmt.Printf("Es un Triangle de base %.0f\n", v.Base)
		default:
			fmt.Printf("Tipo desconocido: %T\n", v)
		}
	}

	// =====================================================================
	// 3. Interfaces compuestas
	// =====================================================================
	fmt.Println("\n--- 3. Interfaces compuestas ---")

	rd := RectConDescripcion{
		Rect:   Rect{Width: 10, Height: 5},
		Nombre: "Mi Rect",
	}

	// Como RectConDescripcion incluye Rect, implementa Shape automáticamente
	var s Shape = rd
	fmt.Printf("Área: %.2f\n", s.Area())
	fmt.Printf("Perímetro: %.2f\n", s.Perimeter())

	// Como también implementa Describible, satisface ShapeCompleto
	var sc ShapeCompleto = rd
	fmt.Printf("Descripción: %s\n", sc.Descripcion())

	// =====================================================================
	// 4. Interfaces múltiples y type assertions para capacidades
	// =====================================================================
	fmt.Println("\n--- 4. Verificar capacidades ---")

	email := EmailAvanzado{Dir: "user@test.com"}
	sms := SMSimple{Numero: "+1234567890"}

	// Función que acepta Notificador y verifica capacidades adicionales
	analizar := func(n Notificador) {
		fmt.Printf("\nAnalizando %T:\n", n)
		fmt.Printf("  ✅ Notificador\n")

		// Verificar si implementa Validador
		if v, ok := n.(Validador); ok {
			fmt.Printf("  ✅ Validador\n")
			if err := v.Validar("test"); err != nil {
				fmt.Printf("     Error: %v\n", err)
			} else {
				fmt.Printf("     Validación OK\n")
			}
		} else {
			fmt.Printf("  ❌ No implementa Validador\n")
		}

		// Verificar si implementa Logger
		if _, ok := n.(Logger); ok {
			fmt.Printf("  ✅ Logger\n")
		} else {
			fmt.Printf("  ❌ No implementa Logger\n")
		}

		// Verificar si implementa NotificadorAvanzado
		if _, ok := n.(NotificadorAvanzado); ok {
			fmt.Printf("  🚀 NotificadorAvanzado (tiene todo)\n")
		}
	}

	analizar(email)
	analizar(sms)

	// =====================================================================
	// 5. Polimorfismo en acción
	// =====================================================================
	fmt.Println("\n--- 5. Polimorfismo ---")

	notificadores := []Notificador{email, sms}
	for _, n := range notificadores {
		_ = n.Enviar("Hola desde Go!")
	}

	fmt.Println("\n✓ Ejemplo completado")
}
