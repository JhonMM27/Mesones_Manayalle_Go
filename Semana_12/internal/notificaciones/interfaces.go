// Package notificaciones implementa un sistema polimórfico de notificaciones.
//
// Demuestra:
//   - Definición de interfaces
//   - Interfaces compuestas (composición)
//   - Implementación implícita (no hay "implements")
//   - Uso de interfaces como tipo de dato
package notificaciones

import "errors"

// =====================================================================
// INTERFACES BÁSICAS
// =====================================================================

// Notificador define la funcionalidad básica de envío de notificaciones.
// Cualquier tipo que implemente estos métodos satisface la interfaz automáticamente.
type Notificador interface {
	EnviarNotificacion(destinatario, mensaje string) error
}

// ValidadorMensaje valida contenido antes del envío.
type ValidadorMensaje interface {
	ValidarMensaje(mensaje string) error
	ValidarDestinatario(destinatario string) error
}

// Rastreador permite hacer seguimiento de notificaciones.
type Rastreador interface {
	ObtenerEstado(id string) (string, error)
	ObtenerEstadisticas() map[string]int
}

// Logger registra eventos del sistema.
type Logger interface {
	Log(nivel, mensaje string)
	LogError(err error)
	LogInfo(mensaje string)
}

// =====================================================================
// INTERFACES COMPUESTAS (composición de interfaces)
// =====================================================================

// NotificadorCompleto combina las funcionalidades básicas de envío y validación.
type NotificadorCompleto interface {
	Notificador
	ValidadorMensaje
}

// NotificadorAvanzado incluye TODAS las funcionalidades.
type NotificadorAvanzado interface {
	Notificador
	ValidadorMensaje
	Rastreador
	Logger
}

// =====================================================================
// Tipos de datos comunes
// =====================================================================

// TipoNotificacion identifica el canal de envío.
type TipoNotificacion string

const (
	Email TipoNotificacion = "email"
	SMS   TipoNotificacion = "sms"
	Push  TipoNotificacion = "push"
	Slack TipoNotificacion = "slack"
)

// EstadoNotificacion es el estado actual de una notificación.
type EstadoNotificacion string

const (
	Pendiente EstadoNotificacion = "pendiente"
	Enviada   EstadoNotificacion = "enviada"
	Fallida   EstadoNotificacion = "fallida"
	Entregada EstadoNotificacion = "entregada"
)

// RegistroNotificacion almacena la info de cada notificación enviada.
type RegistroNotificacion struct {
	ID           string            `json:"id"`
	Tipo         TipoNotificacion  `json:"tipo"`
	Destinatario string            `json:"destinatario"`
	Mensaje      string            `json:"mensaje"`
	Estado       EstadoNotificacion `json:"estado"`
	Timestamp    int64             `json:"timestamp"` // unix nano
	Intentos     int               `json:"intentos"`
	Error        string            `json:"error,omitempty"`
}

// ConfiguracionNotificacion parámetros de configuración.
type ConfiguracionNotificacion struct {
	MaxIntentos      int  `json:"max_intentos"`
	TimeoutSegundos  int  `json:"timeout_segundos"`
	ReintentoAuto    bool `json:"reintento_auto"`
}

// =====================================================================
// Errores comunes (centralizados)
// =====================================================================

var (
	ErrMensajeVacio       = errors.New("mensaje no puede estar vacío")
	ErrDestinatarioVacio  = errors.New("destinatario no puede estar vacío")
	ErrNoEncontrado       = errors.New("notificación no encontrada")
)
