// Package main - Ejemplo 06: CLOSURES
//
// Ejecutar: go run ./examples/06_closures
//
// Conceptos demostrados:
//   - Closures: funciones que capturan variables de su entorno
//   - Estado encapsulado
//   - Fábricas de funciones
//   - Uso de closures para mantener estado entre llamadas
package main

import "fmt"

// =====================================================================
// Closure básico: contador
// =====================================================================

func crearContador() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// =====================================================================
// Closure con acumulador (suma progresiva)
// =====================================================================

func crearAcumulador() func(int) int {
	total := 0
	return func(n int) int {
		total += n
		return total
	}
}

// =====================================================================
// Fábrica de saludos personalizados
// =====================================================================

func crearSaludo(saludo string) func(string) string {
	return func(nombre string) string {
		return saludo + ", " + nombre + "!"
	}
}

// =====================================================================
// Closure con configuración (similar a decorador)
// =====================================================================

type Multiplicador func(int) int

func crearMultiplicador(factor int) Multiplicador {
	return func(n int) int {
		return n * factor
	}
}

// =====================================================================
// Closure que retorna múltiples funciones que comparten estado
// =====================================================================

type Cuenta struct {
	depositar func(int)
	retirar   func(int) error
	saldo     func() int
}

func crearCuenta(saldoInicial int) Cuenta {
	saldo := saldoInicial
	return Cuenta{
		depositar: func(cantidad int) {
			saldo += cantidad
		},
		retirar: func(cantidad int) error {
			if cantidad > saldo {
				return fmt.Errorf("saldo insuficiente: %d < %d", saldo, cantidad)
			}
			saldo -= cantidad
			return nil
		},
		saldo: func() int {
			return saldo
		},
	}
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║  EJEMPLO 06: CLOSURES               ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// =====================================================================
	// 1. Closure básico: contador
	// =====================================================================
	fmt.Println("\n--- 1. Contador con closure ---")

	counter1 := crearContador()
	fmt.Printf("counter1(): %d\n", counter1())
	fmt.Printf("counter1(): %d\n", counter1())
	fmt.Printf("counter1(): %d\n", counter1())

	// counter2 es independiente de counter1
	counter2 := crearContador()
	fmt.Printf("\ncounter2() (nueva instancia): %d\n", counter2())
	fmt.Printf("counter1(): %d (sigue en su estado)\n", counter1())
	fmt.Printf("counter2(): %d\n", counter2())

	// =====================================================================
	// 2. Acumulador
	// =====================================================================
	fmt.Println("\n--- 2. Acumulador ---")

	acc := crearAcumulador()
	fmt.Printf("acc(10) = %d\n", acc(10))
	fmt.Printf("acc(20) = %d\n", acc(20))
	fmt.Printf("acc(5)  = %d\n", acc(5))

	// =====================================================================
	// 3. Fábrica de saludos
	// =====================================================================
	fmt.Println("\n--- 3. Fábrica de saludos ---")

	holaES := crearSaludo("Hola")
	helloEN := crearSaludo("Hello")
	olaPT := crearSaludo("Olá")

	fmt.Printf("%s\n", holaES("Ana"))
	fmt.Printf("%s\n", helloEN("John"))
	fmt.Printf("%s\n", olaPT("João"))

	// =====================================================================
	// 4. Multiplicadores configurables
	// =====================================================================
	fmt.Println("\n--- 4. Multiplicadores configurables ---")

	por2 := crearMultiplicador(2)
	por10 := crearMultiplicador(10)
	por100 := crearMultiplicador(100)

	fmt.Printf("por2(5)   = %d\n", por2(5))
	fmt.Printf("por10(5)  = %d\n", por10(5))
	fmt.Printf("por100(5) = %d\n", por100(5))

	// =====================================================================
	// 5. Cuenta bancaria con closures
	// =====================================================================
	fmt.Println("\n--- 5. Cuenta bancaria ---")

	cuenta := crearCuenta(100)
	fmt.Printf("Saldo inicial: %d\n", cuenta.saldo())

	cuenta.depositar(50)
	fmt.Printf("Después de depositar 50: %d\n", cuenta.saldo())

	if err := cuenta.retirar(30); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Después de retirar 30: %d\n", cuenta.saldo())
	}

	if err := cuenta.retirar(1000); err != nil {
		fmt.Printf("Error esperado: %v\n", err)
	}
	fmt.Printf("Saldo final: %d\n", cuenta.saldo())

	// =====================================================================
	// 6. Closure con filter y map (programación funcional)
	// =====================================================================
	fmt.Println("\n--- 6. Filter y Map con closures ---")

	numeros := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// Filter: solo pares
	pares := filtrar(numeros, func(n int) bool { return n%2 == 0 })
	fmt.Printf("Pares: %v\n", pares)

	// Map: duplicar
	duplicados := mapear(numeros, func(n int) int { return n * 2 })
	fmt.Printf("Duplicados: %v\n", duplicados)

	// Combinar: pares duplicados
	paresDup := mapear(filtrar(numeros, func(n int) bool { return n%2 == 0 }),
		func(n int) int { return n * 2 })
	fmt.Printf("Pares duplicados: %v\n", paresDup)
}

// =====================================================================
// Funciones auxiliares de programación funcional usando closures
// =====================================================================

func filtrar(numeros []int, predicado func(int) bool) []int {
	var resultado []int
	for _, n := range numeros {
		if predicado(n) {
			resultado = append(resultado, n)
		}
	}
	return resultado
}

func mapear(numeros []int, transformador func(int) int) []int {
	resultado := make([]int, len(numeros))
	for i, n := range numeros {
		resultado[i] = transformador(n)
	}
	return resultado
}
