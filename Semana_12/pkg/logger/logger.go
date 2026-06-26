// Package logger implementa un logger reutilizable que cumple con la
// interfaz notificaciones.Logger (implementación implícita).
//
// Este paquete demuestra:
//   - Paquetes reutilizables (pkg/) que pueden ser importados por otros proyectos
//   - Cómo un tipo puede implementar una interfaz de OTRO paquete sin acoplamiento
package logger

import (
	"fmt"
	"log"
	"time"
)

// =====================================================================
// Logger que satisface la interfaz notificaciones.Logger
// =====================================================================
//
// En Go no hace falta declarar "implements Logger". Solo necesitamos
// tener los métodos correctos: Log, LogError, LogInfo.
// Esto es "duck typing" o implementación implícita.

// Logger es un logger que escribe a stdout.
type Logger struct {
	prefijo string
}

// NuevoLogger crea un logger con un prefijo identificador.
func NuevoLogger(prefijo string) *Logger {
	return &Logger{prefijo: prefijo}
}

// Log registra un mensaje con un nivel.
func (l *Logger) Log(nivel, mensaje string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] [%s] [%s] %s\n", timestamp, l.prefijo, nivel, mensaje)
}

// LogError registra un error.
func (l *Logger) LogError(err error) {
	l.Log("ERROR", err.Error())
}

// LogInfo registra un mensaje informativo.
func (l *Logger) LogInfo(mensaje string) {
	l.Log("INFO", mensaje)
}

// =====================================================================
// Versión usando el paquete estándar `log`
// =====================================================================

// StdLogger usa el paquete estándar `log` de Go.
type StdLogger struct {
	prefijo string
}

// NuevoStdLogger crea un logger estándar.
func NuevoStdLogger(prefijo string) *StdLogger {
	return &StdLogger{prefijo: prefijo}
}

// Log registra un mensaje con nivel.
func (s *StdLogger) Log(nivel, mensaje string) {
	log.Printf("[%s] [%s] %s", s.prefijo, nivel, mensaje)
}

// LogError registra un error.
func (s *StdLogger) LogError(err error) {
	s.Log("ERROR", err.Error())
}

// LogInfo registra información.
func (s *StdLogger) LogInfo(mensaje string) {
	s.Log("INFO", mensaje)
}
