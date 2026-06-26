// Package main - Ejemplo 01: STRUCTS BÁSICOS
//
// Ejecutar: go run ./examples/01_structs
//
// Conceptos demostrados:
//   - Definición de structs
//   - Structs con tags (json, db, validate)
//   - Formas de inicialización
//   - Structs anónimos
//   - Structs anidados
package main

import (
	"encoding/json"
	"fmt"
)

// =====================================================================
// Struct básico
// =====================================================================

type Usuario struct {
	ID     int
	Nombre string
	Email  string
}

// =====================================================================
// Struct con tags (útil para JSON, DB, validaciones)
// =====================================================================

type Producto struct {
	ID     int     `json:"id" db:"product_id"`
	Nombre string  `json:"nombre" db:"nombre" validate:"required"`
	Precio float64 `json:"precio" db:"precio" validate:"min=0"`
}

// =====================================================================
// Struct anidado
// =====================================================================

type Direccion struct {
	Calle  string
	Ciudad string
	CP     string
}

type Empresa struct {
	Nombre    string
	Direccion Direccion
	Empleados []Usuario
}

// =====================================================================
// Struct anónimo (sin nombre de tipo)
// =====================================================================

func ejemploStructAnonimo() {
	fmt.Println("\n--- Structs Anónimos ---")

	// Struct anónimo: no tiene nombre, se usa directamente
	var persona struct {
		nombre string
		edad   int
		mascota struct {
			nombre string
			tipo   string
		}
	}
	persona.nombre = "Bob"
	persona.edad = 50
	persona.mascota.nombre = "Fido"
	persona.mascota.tipo = "perro"

	fmt.Printf("Persona: %+v\n", persona)
	fmt.Printf("Mascota: %+v\n", persona.mascota)

	// También se puede inicializar directamente con literal
	empleado := struct {
		id     int
		salario float64
	}{
		id:      100,
		salario: 5000.0,
	}
	fmt.Printf("Empleado anónimo: %+v\n", empleado)
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║  EJEMPLO 01: STRUCTS BÁSICOS       ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// =====================================================================
	// 1. Formas de inicialización
	// =====================================================================
	fmt.Println("\n--- Formas de inicialización ---")

	// Inicialización con valores cero
	var u1 Usuario
	fmt.Printf("Valores cero: %+v\n", u1)

	// Inicialización con valores específicos
	u2 := Usuario{
		ID:     1,
		Nombre: "Juan",
		Email:  "juan@email.com",
	}
	fmt.Printf("Valores específicos: %+v\n", u2)

	// Inicialización parcial (otros campos toman valor cero)
	u3 := Usuario{
		Nombre: "María",
		Email:  "maria@email.com",
	}
	fmt.Printf("Parcial: %+v (ID=%d = cero)\n", u3, u3.ID)

	// Usando punteros (más eficiente para structs grandes)
	u4 := &Usuario{
		ID:     2,
		Nombre: "Pedro",
	}
	fmt.Printf("Puntero: %+v\n", *u4)

	// =====================================================================
	// 2. Struct con tags
	// =====================================================================
	fmt.Println("\n--- Struct con tags JSON ---")

	p := Producto{
		ID:     1,
		Nombre: "Laptop",
		Precio: 999.99,
	}

	// Marshal usa los tags json para serializar
	jsonBytes, _ := json.Marshal(p)
	fmt.Printf("JSON marshalled: %s\n", jsonBytes)

	// Para Unmarshal usar:
	// json.Unmarshal(jsonBytes, &p)

	// =====================================================================
	// 3. Struct anidado
	// =====================================================================
	fmt.Println("\n--- Struct anidado ---")

	emp := Empresa{
		Nombre: "Tech Corp",
		Direccion: Direccion{
			Calle:  "Av. Principal 123",
			Ciudad: "Lima",
			CP:     "15001",
		},
		Empleados: []Usuario{
			{ID: 1, Nombre: "Ana", Email: "ana@tech.com"},
			{ID: 2, Nombre: "Luis", Email: "luis@tech.com"},
		},
	}
	fmt.Printf("Empresa: %s en %s, %s\n", emp.Nombre, emp.Direccion.Ciudad, emp.Direccion.Calle)
	fmt.Printf("Empleados: %d\n", len(emp.Empleados))

	// =====================================================================
	// 4. Structs anónimos
	// =====================================================================
	ejemploStructAnonimo()

	fmt.Println("\n✓ Ejemplo completado")
}
