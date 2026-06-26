package notificaciones

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// =====================================================================
// SMSNotificador: implementa NotificadorAvanzado (todas las interfaces)
// =====================================================================

// SMSNotificador envía notificaciones por SMS.
type SMSNotificador struct {
	apiKey    string
	proveedor string
	registros map[string]*RegistroNotificacion
}

// NuevoSMSNotificador es el constructor.
func NuevoSMSNotificador(apiKey, proveedor string) *SMSNotificador {
	return &SMSNotificador{
		apiKey:    apiKey,
		proveedor: proveedor,
		registros: make(map[string]*RegistroNotificacion),
	}
}

// ---- Implementación de Notificador ----

// EnviarNotificacion envía un SMS.
func (s *SMSNotificador) EnviarNotificacion(destinatario, mensaje string) error {
	if err := s.ValidarDestinatario(destinatario); err != nil {
		return err
	}
	if err := s.ValidarMensaje(mensaje); err != nil {
		return err
	}

	id := fmt.Sprintf("sms_%d", time.Now().UnixNano())
	registro := &RegistroNotificacion{
		ID:           id,
		Tipo:         SMS,
		Destinatario: destinatario,
		Mensaje:      mensaje,
		Estado:       Pendiente,
		Timestamp:    time.Now().UnixNano(),
		Intentos:     1,
	}
	s.registros[id] = registro

	// SMS más rápido que email
	time.Sleep(50 * time.Millisecond)
	s.LogInfo(fmt.Sprintf("Enviando SMS a %s via %s", destinatario, s.proveedor))

	// SMS más confiable (95% éxito)
	if time.Now().UnixNano()%20 == 0 {
		registro.Estado = Fallida
		registro.Error = "Número no válido"
		s.LogError(errors.New(registro.Error))
		return errors.New("fallo al enviar SMS")
	}

	registro.Estado = Enviada
	s.LogInfo(fmt.Sprintf("SMS enviado exitosamente: %s", id))
	return nil
}

// ---- Implementación de ValidadorMensaje ----

// ValidarMensaje SMS tiene un máximo de 160 caracteres.
func (s *SMSNotificador) ValidarMensaje(mensaje string) error {
	if len(mensaje) == 0 {
		return ErrMensajeVacio
	}
	if len(mensaje) > 160 {
		return errors.New("mensaje SMS muy largo (máximo 160 caracteres)")
	}
	return nil
}

// ValidarDestinatario verifica formato de número internacional.
func (s *SMSNotificador) ValidarDestinatario(destinatario string) error {
	if len(destinatario) < 10 {
		return errors.New("número de teléfono muy corto")
	}
	if !strings.HasPrefix(destinatario, "+") && !strings.HasPrefix(destinatario, "0") {
		return errors.New("número debe empezar con + o 0")
	}
	return nil
}

// ---- Implementación de Rastreador ----

// ObtenerEstado retorna el estado de un SMS.
func (s *SMSNotificador) ObtenerEstado(id string) (string, error) {
	registro, existe := s.registros[id]
	if !existe {
		return "", ErrNoEncontrado
	}
	return string(registro.Estado), nil
}

// ObtenerEstadisticas retorna estadísticas agregadas.
func (s *SMSNotificador) ObtenerEstadisticas() map[string]int {
	stats := map[string]int{
		"total":      0,
		"enviados":   0,
		"fallidos":   0,
		"pendientes": 0,
	}
	for _, registro := range s.registros {
		stats["total"]++
		switch registro.Estado {
		case Enviada:
			stats["enviados"]++
		case Fallida:
			stats["fallidos"]++
		case Pendiente:
			stats["pendientes"]++
		}
	}
	return stats
}

// ---- Implementación de Logger ----

// Log registra un mensaje.
func (s *SMSNotificador) Log(nivel, mensaje string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] SMS [%s]: %s\n", timestamp, nivel, mensaje)
}

// LogError registra un error.
func (s *SMSNotificador) LogError(err error) {
	s.Log("ERROR", err.Error())
}

// LogInfo registra información.
func (s *SMSNotificador) LogInfo(mensaje string) {
	s.Log("INFO", mensaje)
}
