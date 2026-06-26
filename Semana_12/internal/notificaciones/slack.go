package notificaciones

import (
	"fmt"
	"time"
)

// =====================================================================
// SlackNotificador: implementación MÍNIMA (solo Notificador)
// =====================================================================

// SlackNotificador envía notificaciones por Slack.
type SlackNotificador struct {
	webhook string
	canal   string
}

// NuevoSlackNotificador es el constructor.
func NuevoSlackNotificador(webhook, canal string) *SlackNotificador {
	return &SlackNotificador{
		webhook: webhook,
		canal:   canal,
	}
}

// EnviarNotificacion es la única implementación (no implementa Validador, Rastreador ni Logger).
func (s *SlackNotificador) EnviarNotificacion(destinatario, mensaje string) error {
	fmt.Printf("🔔 Slack -> Canal: %s | Usuario: %s | Mensaje: %s\n", s.canal, destinatario, mensaje)
	// Simular envío instantáneo
	time.Sleep(10 * time.Millisecond)
	return nil
}
