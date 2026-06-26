// Package main - Ejemplo 02: PUNTEROS
//
// Ejecutar: go run ./examples/02_punteros
//
// Conceptos demostrados:
//   - Declaración de punteros (*int, *struct)
//   - Operador & (tomar dirección)
//   - Operador * (desreferenciar)
//   - new() para asignar memoria
//   - nil en punteros
//   - Paso por valor vs por referencia
package main

import "fmt"

// =====================================================================
// Struct para ejemplos
// =====================================================================

type Persona struct {
	Nombre string
	Edad   int
}

// =====================================================================
// Paso por valor (recibe copia)
// =====================================================================

func modificarPorValor(p Persona) {
	p.Nombre = "MODIFICADO EN FUNCIÓN"
	p.Edad = 999
	fmt.Printf("  Dentro de modificarPorValor: %+v\n", p)
}

// =====================================================================
// Paso por puntero (recibe referencia, modifica el original)
// =====================================================================

func modificarPorPuntero(p *Persona) {
	p.Nombre = "MODIFICADO EN FUNCIÓN"
	p.Edad = 999
	fmt.Printf("  Dentro de modificarPorPuntero: %+v\n", *p)
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║  EJEMPLO 02: PUNTEROS               ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// =====================================================================
	// 1. Declaración y operadores & y *
	// =====================================================================
	fmt.Println("\n--- Operadores & y * ---")

	var x int = 10
	var ptr *int = &x // ptr toma la dirección de x

	fmt.Printf("x    = %d\n", x)
	fmt.Printf("ptr  = %p (dirección de memoria)\n", ptr)
	fmt.Printf("*ptr = %d (valor al que apunta)\n", *ptr)

	// Modificar a través del puntero
	*ptr = 20
	fmt.Printf("Después de *ptr = 20:\n")
	fmt.Printf("x    = %d\n", x)
	fmt.Printf("*ptr = %d\n", *ptr)

	// =====================================================================
	// 2. Función new()
	// =====================================================================
	fmt.Println("\n--- Función new() ---")

	ptr2 := new(int) // asigna memoria para int, inicializa en 0
	fmt.Printf("ptr2     = %p\n", ptr2)
	fmt.Printf("*ptr2    = %d (valor cero)\n", *ptr2)

	*ptr2 = 10
	fmt.Printf("*ptr2    = %d (después de asignar)\n", *ptr2)

	// =====================================================================
	// 3. Puntero a struct
	// =====================================================================
	fmt.Println("\n--- Puntero a struct ---")

	p := Persona{Nombre: "Juan", Edad: 30}
	pPtr := &p

	fmt.Printf("p     = %+v\n", p)
	fmt.Printf("*pPtr = %+v (desreferenciado)\n", *pPtr)

	// Go permite acceder a campos directamente desde el puntero
	// pPtr.Nombre es equivalente a (*pPtr).Nombre
	fmt.Printf("pPtr.Nombre = %s\n", pPtr.Nombre)
	fmt.Printf("pPtr.Edad   = %d\n", pPtr.Edad)

	// Modificar a través del puntero
	pPtr.Edad = 31
	fmt.Printf("Después de pPtr.Edad = 31: %+v\n", p)

	// =====================================================================
	// 4. nil en punteros
	// =====================================================================
	fmt.Println("\n--- nil en punteros ---")

	var nilPtr *int
	if nilPtr == nil {
		fmt.Println("nilPtr es nil (no apunta a nada)")
	}
	// ⚠ Desreferenciar un puntero nil causa panic
	// fmt.Println(*nilPtr)  // ¡NO HACER ESTO! Panic: runtime error

	// =====================================================================
	// 5. Paso por valor vs por puntero
	// =====================================================================
	fmt.Println("\n--- Paso por valor vs por puntero ---")

	original := Persona{Nombre: "Original", Edad: 25}
	fmt.Printf("Antes: %+v\n", original)

	// Paso por valor: NO modifica el original
	modificarPorValor(original)
	fmt.Printf("Después de paso por valor: %+v\n", original)
	fmt.Println("  (el original NO cambió)")

	// Paso por puntero: SÍ modifica el original
	modificarPorPuntero(&original)
	fmt.Printf("Después de paso por puntero: %+v\n", original)
	fmt.Println("  (el original SÍ cambió)")

	// =====================================================================
	// 6. Punteros en slices
	// =====================================================================
	fmt.Println("\n--- Punteros y slices ---")

	personas := []Persona{
		{Nombre: "Ana", Edad: 20},
		{Nombre: "Luis", Edad: 25},
		{Nombre: "María", Edad: 30},
	}

	// Indexar y obtener puntero
	for i := range personas {
		p := &personas[i]
		p.Edad++ // incrementar edad
		fmt.Printf("  %s ahora tiene %d años\n", p.Nombre, p.Edad)
	}

	fmt.Println("\n✓ Ejemplo completado")
}
