// Package api expone endpoints HTTP para el sistema de biblioteca.
//
// Demuestra:
//   - Capa de API/handlers separada de la lógica de negocio
//   - Handlers HTTP que delegan a internal/biblioteca
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/taller/semana12/internal/biblioteca"
)

// =====================================================================
// Handler de biblioteca (expone la lógica via HTTP)
// =====================================================================

// BibliotecaHandler contiene los handlers para las rutas de biblioteca.
type BibliotecaHandler struct {
	biblioteca *biblioteca.Biblioteca
}

// NuevoBibliotecaHandler es el constructor.
func NuevoBibliotecaHandler(b *biblioteca.Biblioteca) *BibliotecaHandler {
	return &BibliotecaHandler{biblioteca: b}
}

// RegistrarRutas registra las rutas HTTP en un mux.
func (h *BibliotecaHandler) RegistrarRutas(mux *http.ServeMux) {
	mux.HandleFunc("GET /libros", h.ListarLibros)
	mux.HandleFunc("GET /libros/{id}", h.ObtenerLibro)
	mux.HandleFunc("GET /usuarios", h.ListarUsuarios)
	mux.HandleFunc("GET /usuarios/{id}", h.ObtenerUsuario)
	mux.HandleFunc("GET /estadisticas", h.ObtenerEstadisticas)
	mux.HandleFunc("POST /prestamos", h.CrearPrestamo)
	mux.HandleFunc("POST /devoluciones", h.DevolverLibro)
}

// ListarLibros GET /libros - retorna todos los libros.
func (h *BibliotecaHandler) ListarLibros(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]interface{}{
		"libros": h.biblioteca.Libros,
		"total":  len(h.biblioteca.Libros),
	})
}

// ObtenerLibro GET /libros/{id} - retorna un libro por ID.
func (h *BibliotecaHandler) ObtenerLibro(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responderError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	libro := h.biblioteca.BuscarLibro(id)
	if libro == nil {
		responderError(w, http.StatusNotFound, "Libro no encontrado")
		return
	}
	responderJSON(w, http.StatusOK, libro)
}

// ListarUsuarios GET /usuarios - retorna todos los usuarios.
func (h *BibliotecaHandler) ListarUsuarios(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]interface{}{
		"usuarios": h.biblioteca.Usuarios,
		"total":    len(h.biblioteca.Usuarios),
	})
}

// ObtenerUsuario GET /usuarios/{id} - retorna un usuario por ID.
func (h *BibliotecaHandler) ObtenerUsuario(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		responderError(w, http.StatusBadRequest, "ID inválido")
		return
	}
	usuario := h.biblioteca.BuscarUsuario(id)
	if usuario == nil {
		responderError(w, http.StatusNotFound, "Usuario no encontrado")
		return
	}
	responderJSON(w, http.StatusOK, usuario)
}

// ObtenerEstadisticas GET /estadisticas - retorna estadísticas.
func (h *BibliotecaHandler) ObtenerEstadisticas(w http.ResponseWriter, r *http.Request) {
	stats := h.biblioteca.ObtenerEstadisticas()
	responderJSON(w, http.StatusOK, map[string]string{"estadisticas": stats})
}

// prestamoRequest body para POST /prestamos.
type prestamoRequest struct {
	LibroID   int `json:"libro_id"`
	UsuarioID int `json:"usuario_id"`
}

// CrearPrestamo POST /prestamos - crea un préstamo.
func (h *BibliotecaHandler) CrearPrestamo(w http.ResponseWriter, r *http.Request) {
	var req prestamoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responderError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if err := h.biblioteca.PrestarLibro(req.LibroID, req.UsuarioID); err != nil {
		responderError(w, http.StatusBadRequest, err.Error())
		return
	}
	responderJSON(w, http.StatusCreated, map[string]string{"mensaje": "Préstamo creado"})
}

// devolucionRequest body para POST /devoluciones.
type devolucionRequest struct {
	LibroID int `json:"libro_id"`
}

// DevolverLibro POST /devoluciones - procesa devolución.
func (h *BibliotecaHandler) DevolverLibro(w http.ResponseWriter, r *http.Request) {
	var req devolucionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responderError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if err := h.biblioteca.DevolverLibro(req.LibroID); err != nil {
		responderError(w, http.StatusBadRequest, err.Error())
		return
	}
	responderJSON(w, http.StatusOK, map[string]string{"mensaje": "Libro devuelto"})
}

// =====================================================================
// Utilidades
// =====================================================================

func responderJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func responderError(w http.ResponseWriter, status int, mensaje string) {
	responderJSON(w, status, map[string]string{"error": mensaje})
}

// =====================================================================
// Servidor de ejemplo (comentado para no auto-ejecutarse)
// =====================================================================

// EjemploServidor muestra cómo arrancar el servidor.
// func EjemploServidor() {
//	b := biblioteca.NuevaBiblioteca("Central", "Av. Principal 123")
//	b.RegistrarUsuario("Ana", "ana@test.com", "555-0101")
//	b.AgregarLibro("El Quijote", "Cervantes", "ISBN-1", 500)
//
//	handler := NuevoBibliotecaHandler(b)
//	mux := http.NewServeMux()
//	handler.RegistrarRutas(mux)
//
//	fmt.Println("Servidor en :8080")
//	http.ListenAndServe(":8080", mux)
// }
//
// Nota: Para arrancar el servidor basta con descomentar y ejecutar:
//   go run ./cmd/app/main.go
// y luego desde otra terminal:
//   curl http://localhost:8080/libros
//   curl -X POST -d '{"libro_id":1,"usuario_id":1}' http://localhost:8080/prestamos

// referencia a fmt para evitar warning de import no usado si se comenta el ejemplo.
var _ = fmt.Sprintf
