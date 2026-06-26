# Semana 12 - Proyecto Go: Structs, Punteros, Interfaces, Funciones y Closures

Proyecto completo en Go que implementa todos los temas del tutorial de la Semana 12,
siguiendo el estándar [golang-standards/project-layout](https://github.com/golang-standards/project-layout).

## 📁 Estructura del proyecto

```
Semana_12/
├── go.mod                              # Módulo y dependencias
├── README.md                           # Este archivo
│
├── cmd/
│   └── app/
│       └── main.go                     # Punto de entrada principal
│
├── internal/                           # Paquetes PRIVADOS del proyecto
│   ├── biblioteca/                     # Sistema de biblioteca
│   │   ├── libro.go                    # Struct Libro + métodos
│   │   ├── usuario.go                  # Struct Usuario + métodos
│   │   ├── prestamo.go                 # Struct Prestamo
│   │   └── biblioteca.go               # Struct Biblioteca + lógica + Demo()
│   │
│   └── notificaciones/                 # Sistema de notificaciones
│       ├── interfaces.go               # Interfaces (Notificador, Validador, etc.)
│       ├── email.go                    # EmailNotificador
│       ├── sms.go                      # SMSNotificador
│       ├── slack.go                    # SlackNotificador
│       └── servicio.go                 # ServicioNotificaciones + Demo()
│
├── pkg/                                # Paquetes REUTILIZABLES
│   └── logger/
│       └── logger.go                   # Logger que implementa notificaciones.Logger
│
├── models/                             # Structs compartidos del dominio
│   └── comunes.go
│
├── api/                                # Capa HTTP
│   └── handlers.go                     # Handlers REST de biblioteca
│
└── examples/                           # Ejemplos ejecutables por tema
    ├── 01_structs/main.go              # Structs: definición, tags, anónimos
    ├── 02_punteros/main.go             # Punteros: &, *, new, nil
    ├── 03_receptores/main.go           # Receptores: valor vs puntero
    ├── 04_interfaces/main.go           # Interfaces, polimorfismo, type assertions
    ├── 05_funciones/main.go            # Funciones variádicas, primera clase
    └── 06_closures/main.go             # Closures y fábricas
```

## 🚀 Cómo ejecutar

### Demo principal (todo integrado)

```powershell
go run ./cmd/app
```

Opciones:
```powershell
go run ./cmd/app -biblioteca      # Solo sistema de biblioteca
go run ./cmd/app -notificaciones  # Solo sistema de notificaciones
go run ./cmd/app -servidor        # Servidor HTTP en :8080
```

### Examples (cada uno por separado)

```powershell
go run ./examples/01_structs
go run ./examples/02_punteros
go run ./examples/03_receptores
go run ./examples/04_interfaces
go run ./examples/05_funciones
go run ./examples/06_closures
```

### Compilar todo

```powershell
go build ./...
```

### Servidor HTTP en acción

```powershell
# Terminal 1: arrancar servidor
go run ./cmd/app -servidor

# Terminal 2: probar endpoints
curl http://localhost:8080/libros
curl -X POST -d '{"libro_id":1,"usuario_id":1}' http://localhost:8080/prestamos
curl http://localhost:8080/estadisticas
```

## 📚 Temas cubiertos

### 1. Structs (`internal/biblioteca/`, `examples/01_structs/`)
- Definición básica de structs
- Tags (`json`, `db`, `validate`)
- Inicialización: valores cero, específicos, parcial, con punteros
- **Structs anónimos** (sin nombre de tipo)
- **Structs anidados** (composición)

### 2. Receptores (`internal/biblioteca/libro.go`, `examples/03_receptores/`)
- **Receptor de valor** `(l Libro)`: para solo lectura
- **Receptor de puntero** `(l *Libro)`: para modificar
- Cuándo usar cada uno (memoria, mutabilidad)
- Conversiones automáticas de Go (`u.Metodo()` ↔ `(&u).Metodo()`)

### 3. Punteros (`examples/02_punteros/`)
- Operador `&` (tomar dirección)
- Operador `*` (desreferenciar)
- Función `new()`
- `nil` y sus peligros
- Paso por valor vs por puntero

### 4. Interfaces (`internal/notificaciones/`, `examples/04_interfaces/`)
- Definición de interfaces
- **Implementación implícita** (duck typing)
- Polimorfismo
- **Interfaces compuestas** (composición)
- **Type assertions**: `v, ok := i.(Tipo)`
- **Type switches**: `switch v := i.(type)`

### 5. Funciones (`examples/05_funciones/`)
- Declaración básica
- **Retornos múltiples**: `func() (int, error)`
- **Named return values**: legibilidad
- **Funciones variádicas**: `func(args ...Tipo)`
- **Funciones como tipos de primera clase**:
  - Asignar a variables
  - Pasar como argumentos
  - Retornar desde funciones
  - Composición

### 6. Closures (`examples/06_closures/`)
- Funciones que capturan variables del entorno
- Estado encapsulado (contadores, acumuladores)
- Fábricas de funciones
- Closures en cuentas bancarias

### 7. Estructura de proyecto (`golang-standards/project-layout`)
- `cmd/`: puntos de entrada ejecutables
- `internal/`: lógica privada del módulo
- `pkg/`: paquetes reutilizables
- `models/`: structs de dominio
- `api/`: capa HTTP/handlers
- `examples/`: ejemplos demostrativos

## 🔑 Conceptos clave demostrados

| Concepto | Dónde verlo |
|---|---|
| Struct + tags | `internal/biblioteca/libro.go` |
| Receptor valor vs puntero | `internal/biblioteca/libro.go` líneas `ObtenerInfo()` vs `Prestar()` |
| Structs anónimos | `examples/01_structs/main.go` |
| Polimorfismo | `internal/notificaciones/servicio.go` |
| Type assertions | `internal/notificaciones/servicio.go` |
| Type switch | `internal/notificaciones/servicio.go` |
| Interfaz compuesta | `internal/notificaciones/interfaces.go` (`NotificadorAvanzado`) |
| Función variádica | `examples/05_funciones/main.go` |
| Función como tipo | `examples/05_funciones/main.go` |
| Closure / fábrica | `examples/06_closures/main.go` |
| go.mod / internal | este proyecto |

## ✅ Verificación

Para verificar que todo compila:

```powershell
go build ./...
go vet ./...
```

Para ejecutar la suite de demos:

```powershell
go run ./cmd/app
```

---

**Taller de Lenguaje de Programación - Go** | Semana 12
