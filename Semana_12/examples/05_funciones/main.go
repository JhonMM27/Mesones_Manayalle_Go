// Package main - Ejemplo 05: FUNCIONES (variádicas, primera clase, retornos múltiples)
//
// Ejecutar: go run ./examples/05_funciones
//
// Conceptos demostrados:
//   - Declaración de funciones
//   - Retornos múltiples
//   - Valores de retorno con nombre (named return values)
//   - Funciones variádicas (...tipo)
//   - Funciones como tipos de primera clase
//   - Funciones como argumentos y valores de retorno
package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// =====================================================================
// 1. Funciones básicas
// =====================================================================

func sumar(a, b int) int { // si todos los args son del mismo tipo, podemos omitir
	return a + b
}

func saludar(nombre string) {
	fmt.Printf("Hola, %s!\n", nombre)
}

// =====================================================================
// 2. Retornos múltiples
// =====================================================================

func dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("división por cero no permitida")
	}
	return a / b, nil
}

// =====================================================================
// 3. Named return values
// =====================================================================

// analizarTexto retorna múltiples valores con nombres (más legible).
func analizarTexto(texto string) (palabras int, caracteres int, lineas int) {
	palabras = len(strings.Fields(texto))
	caracteres = len(texto)
	lineas = len(strings.Split(texto, "\n"))
	return // return implícito: usa las variables con nombre
}

// =====================================================================
// 4. Funciones variádicas
// =====================================================================

// calcularPromedio acepta cualquier cantidad de float64.
func calcularPromedio(numeros ...float64) float64 {
	if len(numeros) == 0 {
		return 0
	}
	var suma float64
	for _, num := range numeros {
		suma += num
	}
	return suma / float64(len(numeros))
}

// LogActividad combina parámetros fijos con variádicos.
func LogActividad(nivel, usuario string, acciones ...string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] %s - Usuario: %s\n", timestamp, nivel, usuario)

	if len(acciones) == 0 {
		fmt.Println("  (Sin acciones registradas)")
		return
	}
	for i, accion := range acciones {
		fmt.Printf("  %d. %s\n", i+1, accion)
	}
	fmt.Println("---")
}

// =====================================================================
// 5. Funciones como tipos de primera clase
// =====================================================================

// Definir tipos para funciones
type (
	Filtro          func(int) bool
	Transformador   func(int) int
	OperacionBinaria func(a, b int) int
)

// aplicar ejecuta un filtro sobre cada elemento.
func aplicar(numeros []int, filtro Filtro) []int {
	var resultado []int
	for _, n := range numeros {
		if filtro(n) {
			resultado = append(resultado, n)
		}
	}
	return resultado
}

// transformar aplica un transformador a cada elemento.
func transformar(numeros []int, t Transformador) []int {
	resultado := make([]int, len(numeros))
	for i, n := range numeros {
		resultado[i] = t(n)
	}
	return resultado
}

// crearMultiplicador es una "fábrica de funciones".
func crearMultiplicador(factor int) OperacionBinaria {
	return func(a, b int) int {
		return (a + b) * factor
	}
}

// =====================================================================
// 6. Combinadores de funciones
// =====================================================================

// componer toma dos funciones y retorna una nueva que aplica ambas.
func componer(f, g OperacionBinaria) OperacionBinaria {
	return func(a, b int) int {
		return g(f(a, b), 0)
	}
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║  EJEMPLO 05: FUNCIONES              ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// =====================================================================
	// 1. Funciones básicas
	// =====================================================================
	fmt.Println("\n--- 1. Funciones básicas ---")
	fmt.Printf("sumar(3, 5) = %d\n", sumar(3, 5))
	saludar("Ana")

	// =====================================================================
	// 2. Retornos múltiples
	// =====================================================================
	fmt.Println("\n--- 2. Retornos múltiples ---")
	if resultado, err := dividir(10, 2); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", resultado)
	}

	if resultado, err := dividir(10, 0); err != nil {
		fmt.Printf("Error esperado: %v\n", err)
	} else {
		fmt.Printf("Resultado: %.2f\n", resultado)
	}

	// =====================================================================
	// 3. Named return values
	// =====================================================================
	fmt.Println("\n--- 3. Named return values ---")
	texto := "Hola mundo\ndesde Go\nAprendiendo funciones"
	p, c, l := analizarTexto(texto)
	fmt.Printf("Palabras: %d, Caracteres: %d, Líneas: %d\n", p, c, l)

	// =====================================================================
	// 4. Funciones variádicas
	// =====================================================================
	fmt.Println("\n--- 4. Funciones variádicas ---")

	prom1 := calcularPromedio(8.5, 9.0, 7.5, 8.0)
	prom2 := calcularPromedio(5.0)
	promVacio := calcularPromedio()
	fmt.Printf("Promedios: %.2f, %.2f, %.2f\n", prom1, prom2, promVacio)

	LogActividad("INFO", "juan.perez",
		"Inicio de sesión",
		"Búsqueda de libro: Dune",
		"Préstamo exitoso",
	)

	LogActividad("ERROR", "sistema")

	// Pasar slice con operador ...
	acciones := []string{"Backup de datos", "Limpieza de archivos", "Actualización de índices"}
	LogActividad("SYSTEM", "admin", acciones...)

	// =====================================================================
	// 5. Funciones como tipos de primera clase
	// =====================================================================
	fmt.Println("\n--- 5. Funciones como tipos de primera clase ---")

	// Asignar función a variable
	double := func(x int) int { return x * 2 }
	triple := func(x int) int { return x * 3 }
	fmt.Printf("double(5) = %d\n", double(5))
	fmt.Printf("triple(5) = %d\n", triple(5))

	// Pasar función como argumento
	numeros := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	pares := aplicar(numeros, func(n int) bool { return n%2 == 0 })
	fmt.Printf("Pares: %v\n", pares)

	mayoresA5 := aplicar(numeros, func(n int) bool { return n > 5 })
	fmt.Printf("Mayores a 5: %v\n", mayoresA5)

	// Transformar
	duplicados := transformar(numeros, double)
	fmt.Printf("Duplicados: %v\n", duplicados)

	// =====================================================================
	// 6. Fábrica de funciones
	// =====================================================================
	fmt.Println("\n--- 6. Fábrica de funciones ---")

	multPor2 := crearMultiplicador(2)
	multPor10 := crearMultiplicador(10)

	fmt.Printf("multPor2(3, 4) = %d\n", multPor2(3, 4))   // (3+4)*2 = 14
	fmt.Printf("multPor10(3, 4) = %d\n", multPor10(3, 4)) // (3+4)*10 = 70

	// =====================================================================
	// 7. Composición de funciones
	// =====================================================================
	fmt.Println("\n--- 7. Composición ---")

	sumar := func(a, b int) int { return a + b }
	duplicar := func(x, _ int) int { return x * 2 }

	sumarYDup := componer(sumar, duplicar)
	fmt.Printf("(3 + 4) duplicado = %d\n", sumarYDup(3, 4)) // duplica 7 = 14

	fmt.Println("\n✓ Ejemplo completado")
}
