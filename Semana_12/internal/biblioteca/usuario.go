package biblioteca

import (
	"fmt"
	"strings"
)

// =====================================================================
// Struct anidado (Dirección dentro de Empresa)
// =====================================================================

// Direccion es un struct que se reutiliza como campo en Empresa.
type Direccion struct {
	Calle  string `json:"calle"`
	Ciudad string `json:"ciudad"`
	CP     string `json:"cp"`
}

// Empresa demuestra composición de structs (struct anidado).
type Empresa struct {
	Nombre    string     `json:"nombre"`
	Direccion Direccion  `json:"direccion"`
	Empleados []Usuario  `json:"empleados"`
}

// =====================================================================
// Struct Usuario
// =====================================================================

// Usuario representa a un usuario de la biblioteca.
type Usuario struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	Email    string `json:"email"`
	Telefono string `json:"telefono"`
	Activo   bool   `json:"activo"`
}

// =====================================================================
// MÉTODOS CON RECEPTOR DE VALOR (no modifican)
// =====================================================================

// ObtenerResumen retorna un resumen del usuario.
// Usa receptor de VALOR porque solo LEE.
func (u Usuario) ObtenerResumen() string {
	estado := "Inactivo"
	if u.Activo {
		estado = "Activo"
	}
	return fmt.Sprintf("%s (%s) - %s", u.Nombre, u.Email, estado)
}

// PuedePrestar verifica si el usuario puede pedir préstamos.
// Usa receptor de VALOR porque solo LEE.
func (u Usuario) PuedePrestar() bool {
	return u.Activo && u.Email != "" && u.Nombre != ""
}

// =====================================================================
// MÉTODOS CON RECEPTOR DE PUNTERO (sí modifican)
// =====================================================================

// Activar activa la cuenta del usuario.
// Usa receptor de PUNTERO porque MODIFICA el estado.
func (u *Usuario) Activar() {
	u.Activo = true
}

// Desactivar desactiva la cuenta del usuario.
// Usa receptor de PUNTERO porque MODIFICA el estado.
func (u *Usuario) Desactivar() {
	u.Activo = false
}

// ActualizarContacto actualiza información de contacto.
// Usa receptor de PUNTERO porque MODIFICA el estado.
func (u *Usuario) ActualizarContacto(email, telefono string) error {
	if !strings.Contains(email, "@") {
		return fmt.Errorf("email inválido: %s", email)
	}
	u.Email = email
	u.Telefono = telefono
	return nil
}
