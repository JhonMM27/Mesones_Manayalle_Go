package biblioteca

import (
	"fmt"
	"strings"
	"time"
)

// =====================================================================
// Struct Biblioteca (composición de los structs anteriores)
// =====================================================================

// Biblioteca es el struct principal que maneja todo el sistema.
// Usa composición: contiene slices de Libro, Usuario y Prestamo.
type Biblioteca struct {
	Nombre     string     `json:"nombre"`
	Direccion  string     `json:"direccion"`
	Libros     []Libro    `json:"libros"`
	Usuarios   []Usuario  `json:"usuarios"`
	Prestamos  []Prestamo `json:"prestamos"`
	proximoID  int        // campo privado (no exportado)
}

// =====================================================================
// Constructor (patrón idiomático en Go)
// =====================================================================

// NuevaBiblioteca es el constructor del struct Biblioteca.
func NuevaBiblioteca(nombre, direccion string) *Biblioteca {
	return &Biblioteca{
		Nombre:    nombre,
		Direccion: direccion,
		Libros:    make([]Libro, 0),
		Usuarios:  make([]Usuario, 0),
		Prestamos: make([]Prestamo, 0),
		proximoID: 1,
	}
}

// =====================================================================
// MÉTODOS CON RECEPTOR DE PUNTERO (modifican el estado de la biblioteca)
// =====================================================================

// AgregarLibro añade un nuevo libro a la biblioteca.
func (b *Biblioteca) AgregarLibro(titulo, autor, isbn string, paginas int) (*Libro, error) {
	if titulo == "" || autor == "" {
		return nil, fmt.Errorf("título y autor son obligatorios")
	}
	// Verificar que no exista un libro con el mismo ISBN
	for _, libro := range b.Libros {
		if libro.ISBN == isbn && isbn != "" {
			return nil, fmt.Errorf("ya existe un libro con ISBN: %s", isbn)
		}
	}

	libro := Libro{
		ID:       b.proximoID,
		Titulo:   titulo,
		Autor:    autor,
		ISBN:     isbn,
		Paginas:  paginas,
		Prestado: false,
	}
	b.Libros = append(b.Libros, libro)
	b.proximoID++
	return &libro, nil
}

// RegistrarUsuario registra un nuevo usuario.
func (b *Biblioteca) RegistrarUsuario(nombre, email, telefono string) (*Usuario, error) {
	if nombre == "" || email == "" {
		return nil, fmt.Errorf("nombre y email son obligatorios")
	}
	if !strings.Contains(email, "@") {
		return nil, fmt.Errorf("email inválido: %s", email)
	}
	for _, usuario := range b.Usuarios {
		if usuario.Email == email {
			return nil, fmt.Errorf("ya existe un usuario con email: %s", email)
		}
	}

	usuario := Usuario{
		ID:       b.proximoID,
		Nombre:   nombre,
		Email:    email,
		Telefono: telefono,
		Activo:   true,
	}
	b.Usuarios = append(b.Usuarios, usuario)
	b.proximoID++
	return &usuario, nil
}

// =====================================================================
// MÉTODOS CON RECEPTOR DE VALOR (solo lectura)
// =====================================================================

// BuscarLibro busca un libro por ID. Retorna puntero para permitir modificaciones.
// Usa receptor de VALOR porque solo LEE, pero retorna puntero al original.
func (b Biblioteca) BuscarLibro(id int) *Libro {
	for i, libro := range b.Libros {
		if libro.ID == id {
			return &b.Libros[i]
		}
	}
	return nil
}

// BuscarUsuario busca un usuario por ID.
func (b Biblioteca) BuscarUsuario(id int) *Usuario {
	for i, usuario := range b.Usuarios {
		if usuario.ID == id {
			return &b.Usuarios[i]
		}
	}
	return nil
}

// =====================================================================
// MÉTODOS CON RECEPTOR DE PUNTERO (modifican múltiples estados)
// =====================================================================

// PrestarLibro realiza el préstamo de un libro a un usuario.
func (b *Biblioteca) PrestarLibro(libroID, usuarioID int) error {
	libro := b.BuscarLibro(libroID)
	if libro == nil {
		return fmt.Errorf("libro con ID %d no encontrado", libroID)
	}
	usuario := b.BuscarUsuario(usuarioID)
	if usuario == nil {
		return fmt.Errorf("usuario con ID %d no encontrado", usuarioID)
	}
	if !usuario.PuedePrestar() {
		return fmt.Errorf("el usuario %s no puede realizar préstamos", usuario.Nombre)
	}
	if !libro.EsPrestable() {
		return fmt.Errorf("el libro '%s' no se puede prestar", libro.Titulo)
	}

	if err := libro.Prestar(); err != nil {
		return err
	}

	prestamo := NuevoPrestamo(b.proximoID, libroID, usuarioID)
	b.Prestamos = append(b.Prestamos, *prestamo)
	b.proximoID++
	return nil
}

// DevolverLibro procesa la devolución de un libro.
func (b *Biblioteca) DevolverLibro(libroID int) error {
	libro := b.BuscarLibro(libroID)
	if libro == nil {
		return fmt.Errorf("libro con ID %d no encontrado", libroID)
	}

	// Buscar préstamo activo
	var prestamoActivo *Prestamo
	for i := range b.Prestamos {
		if b.Prestamos[i].LibroID == libroID && !b.Prestamos[i].Devuelto {
			prestamoActivo = &b.Prestamos[i]
			break
		}
	}
	if prestamoActivo == nil {
		return fmt.Errorf("no se encontró préstamo activo para el libro '%s'", libro.Titulo)
	}

	if err := libro.Devolver(); err != nil {
		return err
	}
	prestamoActivo.MarcarDevuelto()
	return nil
}

// =====================================================================
// ESTADÍSTICAS Y REPORTES (receptor de VALOR)
// =====================================================================

// ObtenerEstadisticas retorna estadísticas de la biblioteca.
// Usa receptor de VALOR porque solo LEE información.
func (b Biblioteca) ObtenerEstadisticas() string {
	totalLibros := len(b.Libros)
	librosPrestados := 0
	usuariosActivos := 0
	prestamosActivos := 0

	for _, libro := range b.Libros {
		if libro.Prestado {
			librosPrestados++
		}
	}
	for _, usuario := range b.Usuarios {
		if usuario.Activo {
			usuariosActivos++
		}
	}
	for _, prestamo := range b.Prestamos {
		if !prestamo.Devuelto {
			prestamosActivos++
		}
	}

	return fmt.Sprintf(`📊 Estadísticas de %s:
📚 Total de libros: %d
📕 Libros disponibles: %d
📖 Libros prestados: %d
👥 Usuarios activos: %d
📋 Préstamos activos: %d`,
		b.Nombre, totalLibros, totalLibros-librosPrestados, librosPrestados, usuariosActivos, prestamosActivos)
}

// ListarLibrosDisponibles muestra todos los libros disponibles.
func (b Biblioteca) ListarLibrosDisponibles() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("📚 Libros Disponibles:")

	disponibles := 0
	for _, libro := range b.Libros {
		if !libro.Prestado {
			fmt.Printf(" %s", libro.ObtenerInfo())
			if libro.EsLibroGrande() {
				fmt.Printf(" 📖 [Libro extenso: %d páginas]", libro.Paginas)
			}
			fmt.Println()
			disponibles++
		}
	}
	if disponibles == 0 {
		fmt.Println(" No hay libros disponibles")
	}
}

// =====================================================================
// Demostración de uso
// =====================================================================

// Demo ejecuta un escenario completo del sistema de biblioteca.
func Demo() {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("🏛 SISTEMA DE BIBLIOTECA - DEMO PRÁCTICA")
	fmt.Println(strings.Repeat("=", 60))

	// PASO 1: Crear biblioteca
	biblioteca := NuevaBiblioteca("Biblioteca Central", "Av. Principal 123")
	fmt.Printf("\n✅ Biblioteca creada: %s\n", biblioteca.Nombre)

	// PASO 2: Agregar libros
	fmt.Println("\n📚 Agregando libros...")
	libros := []struct {
		titulo, autor, isbn string
		paginas             int
	}{
		{"El Quijote", "Miguel de Cervantes", "978-84-376-0495-4", 863},
		{"Cien Años de Soledad", "Gabriel García Márquez", "978-84-376-0494-7", 471},
		{"Go Programming", "Alan Donovan", "978-0-13-235088-4", 380},
		{"Clean Code", "Robert Martin", "978-0-13-419044-0", 464},
	}
	for _, l := range libros {
		libro, err := biblioteca.AgregarLibro(l.titulo, l.autor, l.isbn, l.paginas)
		if err != nil {
			fmt.Printf(" ❌ Error: %v\n", err)
		} else {
			fmt.Printf(" ✅ Agregado: %s\n", libro.ObtenerInfo())
		}
	}

	// PASO 3: Registrar usuarios
	fmt.Println("\n👥 Registrando usuarios...")
	usuariosData := []struct {
		nombre, email, telefono string
	}{
		{"Ana García", "ana.garcia@email.com", "555-0101"},
		{"Carlos López", "carlos.lopez@email.com", "555-0102"},
		{"María Rodríguez", "maria.rodriguez@email.com", "555-0103"},
	}
	usuarioIDs := []int{}
	for _, u := range usuariosData {
		usuario, err := biblioteca.RegistrarUsuario(u.nombre, u.email, u.telefono)
		if err != nil {
			fmt.Printf(" ❌ Error: %v\n", err)
		} else {
			fmt.Printf(" ✅ Registrado (ID=%d): %s\n", usuario.ID, usuario.ObtenerResumen())
			usuarioIDs = append(usuarioIDs, usuario.ID)
		}
	}

	// PASO 4: Realizar préstamos
	fmt.Println("\n📋 Realizando préstamos...")
	prestamos := []struct{ libroID, usuarioID int }{
		{1, usuarioIDs[0]}, // Ana toma El Quijote
		{2, usuarioIDs[2]}, // María toma Cien Años de Soledad
		{3, usuarioIDs[1]}, // Carlos toma Go Programming
	}
	for _, p := range prestamos {
		err := biblioteca.PrestarLibro(p.libroID, p.usuarioID)
		if err != nil {
			fmt.Printf(" ❌ Error en préstamo: %v\n", err)
		} else {
			libro := biblioteca.BuscarLibro(p.libroID)
			usuario := biblioteca.BuscarUsuario(p.usuarioID)
			fmt.Printf(" ✅ %s prestó '%s'\n", usuario.Nombre, libro.Titulo)
		}
	}

	// PASO 5: Mostrar libros disponibles
	biblioteca.ListarLibrosDisponibles()

	// PASO 6: Devolver un libro
	fmt.Println("\n🔄 Devolviendo libro...")
	if err := biblioteca.DevolverLibro(1); err != nil {
		fmt.Printf(" ❌ Error en devolución: %v\n", err)
	} else {
		fmt.Println(" ✅ El Quijote devuelto correctamente")
	}

	// PASO 7: Mostrar estadísticas finales
	fmt.Println("\n" + biblioteca.ObtenerEstadisticas())

	// PASO 8: Demostrar diferencia entre receptor de valor y puntero
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("🔍 DEMO: Diferencia entre receptores")
	libro := biblioteca.BuscarLibro(4) // Clean Code
	fmt.Printf("Estado inicial: %s\n", libro.ObtenerInfo())
	if err := libro.Prestar(); err != nil { // modifica el struct
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Printf("Después del préstamo: %s\n", libro.ObtenerInfo())
	}
	fmt.Printf("¿Es prestable? (no modifica): %v\n", libro.EsPrestable())
	fmt.Printf("¿Es libro grande?: %v\n", libro.EsLibroGrande())

	// Pequeña pausa solo para no spamear el output
	_ = time.Now()
}
