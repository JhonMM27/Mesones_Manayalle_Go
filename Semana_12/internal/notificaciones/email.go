package notificaciones

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// =====================================================================
// EmailNotificador: implementa Notificador, ValidadorMensaje, Rastreador y Logger
// (cumple la interfaz NotificadorAvanzado)
// =====================================================================

// EmailNotificador envía notificaciones por email.
type EmailNotificador struct {
	servidor      string
	puerto        int
	usuario       string
	password      string
	configuracion ConfiguracionNotificacion
	registros     map[string]*RegistroNotificacion
}

// NuevoEmailNotificador es el constructor.
func NuevoEmailNotificador(servidor string, puerto int, usuario, password string) *EmailNotificador {
	return &EmailNotificador{
		servidor: servidor,
		puerto:   puerto,
		usuario:  usuario,
		password: password,
		configuracion: ConfiguracionNotificacion{
			MaxIntentos:     3,
			TimeoutSegundos: 30,
			ReintentoAuto:   true,
		},
		registros: make(map[string]*RegistroNotificacion),
	}
}

// ---- Implementación de Notificador ----

// EnviarNotificacion implementa Notificador.
func (e *EmailNotificador) EnviarNotificacion(destinatario, mensaje string) error {
	if err := e.ValidarDestinatario(destinatario); err != nil {
		return err
	}
	if err := e.ValidarMensaje(mensaje); err != nil {
		return err
	}

	id := fmt.Sprintf("email_%d", time.Now().UnixNano())
	registro := &RegistroNotificacion{
		ID:           id,
		Tipo:         Email,
		Destinatario: destinatario,
		Mensaje:      mensaje,
		Estado:       Pendiente,
		Timestamp:    time.Now().UnixNano(),
		Intentos:     1,
	}
	e.registros[id] = registro

	// Simular latencia de red
	time.Sleep(100 * time.Millisecond)

	// Simular éxito/fallo (90% éxito)
	if time.Now().UnixNano()%10 == 0 {
		registro.Estado = Fallida
		registro.Error = "Servidor SMTP no disponible"
		e.LogError(errors.New(registro.Error))
		return fmt.Errorf("fallo al enviar email: %s", registro.Error)
	}

	registro.Estado = Enviada
	e.LogInfo(fmt.Sprintf("Email enviado exitosamente: %s", id))
	return nil
}

// ---- Implementación de ValidadorMensaje ----

// ValidarMensaje valida el mensaje (máximo 1000 caracteres).
func (e *EmailNotificador) ValidarMensaje(mensaje string) error {
	if len(mensaje) == 0 {
		return ErrMensajeVacio
	}
	if len(mensaje) > 1000 {
		return errors.New("mensaje muy largo (máximo 1000 caracteres)")
	}
	return nil
}

// ValidarDestinatario valida el formato de email.
func (e *EmailNotificador) ValidarDestinatario(destinatario string) error {
	if !strings.Contains(destinatario, "@") {
		return errors.New("email inválido: debe contener @")
	}
	if !strings.Contains(destinatario, ".") {
		return errors.New("email inválido: debe contener dominio")
	}
	return nil
}

// ---- Implementación de Rastreador ----

// ObtenerEstado retorna el estado de una notificación por ID.
func (e *EmailNotificador) ObtenerEstado(id string) (string, error) {
	registro, existe := e.registros[id]
	if !existe {
		return "", ErrNoEncontrado
	}
	return string(registro.Estado), nil
}

// ObtenerEstadisticas retorna estadísticas agregadas.
func (e *EmailNotificador) ObtenerEstadisticas() map[string]int {
	stats := map[string]int{
		"total":      0,
		"enviadas":   0,
		"fallidas":   0,
		"pendientes": 0,
	}
	for _, registro := range e.registros {
		stats["total"]++
		switch registro.Estado {
		case Enviada:
			stats["enviadas"]++
		case Fallida:
			stats["fallidas"]++
		case Pendiente:
			stats["pendientes"]++
		}
	}
	return stats
}

// ---- Implementación de Logger ----

// Log registra un mensaje con nivel.
func (e *EmailNotificador) Log(nivel, mensaje string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] EMAIL [%s]: %s\n", timestamp, nivel, mensaje)
}

// LogError registra un error.
func (e *EmailNotificador) LogError(err error) {
	e.Log("ERROR", err.Error())
}

// LogInfo registra un mensaje informativo.
func (e *EmailNotificador) LogInfo(mensaje string) {
	e.Log("INFO", mensaje)
}
