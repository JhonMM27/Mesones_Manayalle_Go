// Punto de entrada principal de la aplicación.
//
// Este programa ejecuta el demo completo del sistema:
//  1. Sistema de biblioteca (structs + receptores + lógica de negocio)
//  2. Sistema de notificaciones (interfaces + polimorfismo)
//
// Uso:
//   go run ./cmd/app
//   go run ./cmd/app -biblioteca
//   go run ./cmd/app -notificaciones
//   go run ./cmd/app -servidor   # arranca HTTP server en :8080
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/taller/semana12/api"
	"github.com/taller/semana12/internal/biblioteca"
	"github.com/taller/semana12/internal/notificaciones"
)

func main() {
	// Flags para elegir qué demo ejecutar
	bibliotecaFlag := flag.Bool("biblioteca", false, "Ejecutar solo el demo de biblioteca")
	notifFlag := flag.Bool("notificaciones", false, "Ejecutar solo el demo de notificaciones")
	servidorFlag := flag.Bool("servidor", false, "Arrancar el servidor HTTP")
	flag.Parse()

	switch {
	case *servidorFlag:
		arrancarServidor()
	case *bibliotecaFlag:
		biblioteca.Demo()
	case *notifFlag:
		notificaciones.Demo()
	default:
		// Demo completo
		fmt.Println("\n" + banner())
		fmt.Println("Ejecutando DEMO COMPLETO")
		fmt.Println(banner())
		biblioteca.Demo()
		notificaciones.Demo()
		fmt.Println("\n" + banner())
		fmt.Println("✓ DEMO COMPLETO FINALIZADO")
		fmt.Println(banner())
	}
}

func banner() string {
	return "═══════════════════════════════════════════════════════════"
}

// arrancarServidor arranca el servidor HTTP con los handlers.
func arrancarServidor() {
	fmt.Println("🚀 Iniciando servidor en :8080...")

	// Crear biblioteca con datos de ejemplo
	b := biblioteca.NuevaBiblioteca("Biblioteca Central", "Av. Principal 123")
	b.AgregarLibro("El Quijote", "Miguel de Cervantes", "978-84-376-0495-4", 863)
	b.AgregarLibro("Cien Años de Soledad", "Gabriel García Márquez", "978-84-376-0494-7", 471)
	b.AgregarLibro("Go Programming", "Alan Donovan", "978-0-13-235088-4", 380)
	b.AgregarLibro("Clean Code", "Robert Martin", "978-0-13-419044-0", 464)
	b.RegistrarUsuario("Ana García", "ana@email.com", "555-0101")
	b.RegistrarUsuario("Carlos López", "carlos@email.com", "555-0102")

	// Configurar rutas
	mux := http.NewServeMux()
	handler := api.NuevoBibliotecaHandler(b)
	handler.RegistrarRutas(mux)

	// Ruta raíz con info
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"mensaje":"API de Biblioteca","endpoints":["GET /libros","GET /libros/{id}","GET /usuarios","GET /estadisticas","POST /prestamos","POST /devoluciones"]}`)
	})

	fmt.Println("✓ Servidor listo. Endpoints:")
	fmt.Println("   GET  http://localhost:8080/")
	fmt.Println("   GET  http://localhost:8080/libros")
	fmt.Println("   GET  http://localhost:8080/libros/1")
	fmt.Println("   GET  http://localhost:8080/usuarios")
	fmt.Println("   GET  http://localhost:8080/estadisticas")
	fmt.Println("   POST http://localhost:8080/prestamos  body: {\"libro_id\":1,\"usuario_id\":1}")
	fmt.Println("   POST http://localhost:8080/devoluciones  body: {\"libro_id\":1}")
	fmt.Println()
	fmt.Println("Ctrl+C para detener.")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Error en servidor: %v", err)
	}
}
