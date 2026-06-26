package notificaciones

import (
	"fmt"
	"strings"
)

// =====================================================================
// ServicioNotificaciones: orquesta múltiples notificadores (polimorfismo)
// =====================================================================

// ServicioNotificaciones es el servicio principal que maneja múltiples notificadores.
type ServicioNotificaciones struct {
	notificadores []Notificador
	logger        Logger
}

// NuevoServicioNotificaciones es el constructor.
func NuevoServicioNotificaciones() *ServicioNotificaciones {
	return &ServicioNotificaciones{
		notificadores: make([]Notificador, 0),
	}
}

// AgregarNotificador añade un notificador al servicio.
func (sn *ServicioNotificaciones) AgregarNotificador(notificador Notificador) {
	sn.notificadores = append(sn.notificadores, notificador)
	if sn.logger != nil {
		sn.logger.LogInfo(fmt.Sprintf("Notificador agregado: %T", notificador))
	}
}

// EstablecerLogger configura el logger global.
func (sn *ServicioNotificaciones) EstablecerLogger(logger Logger) {
	sn.logger = logger
}

// EnviarATodos envía la notificación a través de TODOS los notificadores.
func (sn *ServicioNotificaciones) EnviarATodos(destinatario, mensaje string) map[string]error {
	resultados := make(map[string]error)

	if sn.logger != nil {
		sn.logger.LogInfo(fmt.Sprintf("Enviando a %d notificadores", len(sn.notificadores)))
	}

	for _, notificador := range sn.notificadores {
		tipoNotificador := fmt.Sprintf("%T", notificador)
		err := notificador.EnviarNotificacion(destinatario, mensaje)
		resultados[tipoNotificador] = err

		if sn.logger != nil {
			if err != nil {
				sn.logger.LogError(fmt.Errorf("%s falló: %v", tipoNotificador, err))
			} else {
				sn.logger.LogInfo(fmt.Sprintf("%s éxito", tipoNotificador))
			}
		}
	}
	return resultados
}

// EnviarConValidacion envía solo a notificadores que implementen ValidadorMensaje.
func (sn *ServicioNotificaciones) EnviarConValidacion(destinatario, mensaje string) map[string]error {
	resultados := make(map[string]error)

	for _, notificador := range sn.notificadores {
		tipoNotificador := fmt.Sprintf("%T", notificador)

		// Type assertion: ¿implementa ValidadorMensaje?
		if validador, implementa := notificador.(ValidadorMensaje); implementa {
			if err := validador.ValidarMensaje(mensaje); err != nil {
				resultados[tipoNotificador] = fmt.Errorf("validación inválida: %v", err)
				continue
			}
			if err := validador.ValidarDestinatario(destinatario); err != nil {
				resultados[tipoNotificador] = fmt.Errorf("destinatario inválido: %v", err)
				continue
			}
		}

		// Enviar
		err := notificador.EnviarNotificacion(destinatario, mensaje)
		resultados[tipoNotificador] = err
	}
	return resultados
}

// =====================================================================
// Funciones de utilidad (reciben interfaces = polimorfismo)
// =====================================================================

// ProbarNotificador prueba un notificador individual.
func ProbarNotificador(n Notificador, destinatario, mensaje string) {
	fmt.Printf("\n🧪 Probando %T:\n", n)
	fmt.Printf("   Enviando: %s\n", mensaje)
	if err := n.EnviarNotificacion(destinatario, mensaje); err != nil {
		fmt.Printf("   ❌ Error: %v\n", err)
	} else {
		fmt.Printf("   ✅ Enviado correctamente\n")
	}
}

// AnalizarCapacidadesNotificador usa type assertions para verificar qué interfaces implementa.
func AnalizarCapacidadesNotificador(n Notificador) {
	fmt.Printf("\n🔍 Analizando capacidades de %T:\n", n)
	capacidades := []string{}

	if _, implementa := n.(Notificador); implementa {
		capacidades = append(capacidades, "✅ Notificador (envío básico)")
	}
	if _, implementa := n.(ValidadorMensaje); implementa {
		capacidades = append(capacidades, "✅ ValidadorMensaje (validación)")
	}
	if _, implementa := n.(Rastreador); implementa {
		capacidades = append(capacidades, "✅ Rastreador (seguimiento)")
	}
	if _, implementa := n.(Logger); implementa {
		capacidades = append(capacidades, "✅ Logger (registro de eventos)")
	}
	if _, implementa := n.(NotificadorCompleto); implementa {
		capacidades = append(capacidades, "🎯 NotificadorCompleto")
	}
	if _, implementa := n.(NotificadorAvanzado); implementa {
		capacidades = append(capacidades, "🚀 NotificadorAvanzado")
	}

	for _, capacidad := range capacidades {
		fmt.Printf("   %s\n", capacidad)
	}
}

// ProcesarNotificadorPorTipo usa type switch para lógica específica por tipo.
func ProcesarNotificadorPorTipo(n Notificador, destinatario, mensaje string) {
	switch notificador := n.(type) {
	case *EmailNotificador:
		fmt.Printf("📧 Procesando como EmailNotificador... Servidor: %s:%d\n",
			notificador.servidor, notificador.puerto)
		notificador.EnviarNotificacion(destinatario, mensaje)

	case *SMSNotificador:
		fmt.Printf("📱 Procesando como SMSNotificador... Proveedor: %s\n", notificador.proveedor)
		notificador.EnviarNotificacion(destinatario, mensaje)

	case *SlackNotificador:
		fmt.Printf("💬 Procesando como SlackNotificador... Canal: %s\n", notificador.canal)
		notificador.EnviarNotificacion(destinatario, mensaje)

	default:
		fmt.Printf("❓ Tipo desconocido: %T\n", notificador)
		notificador.EnviarNotificacion(destinatario, mensaje)
	}
}

// Demo ejecuta un escenario completo del sistema de notificaciones.
func Demo() {
	sep := strings.Repeat("-", 40)
	fmt.Println("\n" + sep)
	fmt.Println("🔔 SISTEMA DE NOTIFICACIONES - INTERFACES EN ACCIÓN")
	fmt.Println(sep)

	// Crear diferentes notificadores
	email := NuevoEmailNotificador("smtp.gmail.com", 587, "app@empresa.com", "password")
	sms := NuevoSMSNotificador("api-key-123", "Twilio")
	slack := NuevoSlackNotificador("https://hooks.slack.com/...", "#general")

	// Servicio principal
	servicio := NuevoServicioNotificaciones()
	// Email también implementa Logger, lo usamos como logger del servicio
	servicio.EstablecerLogger(email)

	// Agregar notificadores
	servicio.AgregarNotificador(email)
	servicio.AgregarNotificador(sms)
	servicio.AgregarNotificador(slack)

	// 1. POLIMORFISMO BÁSICO
	fmt.Println("\n📋 1. POLIMORFISMO BÁSICO:")
	fmt.Println(sep)
	notificadores := []Notificador{email, sms, slack}
	for _, n := range notificadores {
		ProbarNotificador(n, "usuario@ejemplo.com", "¡Hola desde Go!")
	}

	// 2. TYPE ASSERTIONS Y CAPACIDADES
	fmt.Println("\n📋 2. TYPE ASSERTIONS Y CAPACIDADES:")
	fmt.Println(sep)
	for _, n := range notificadores {
		AnalizarCapacidadesNotificador(n)
	}

	// 3. TYPE SWITCH EN ACCIÓN
	fmt.Println("\n📋 3. TYPE SWITCH EN ACCIÓN:")
	fmt.Println(sep)
	for _, n := range notificadores {
		ProcesarNotificadorPorTipo(n, "+54911234567", "Mensaje tipo específico")
	}

	// 4. INTERFACES COMPUESTAS
	fmt.Println("\n📋 4. INTERFACES COMPUESTAS:")
	fmt.Println(sep)
	verificarInterfaceCompuesta := func(n Notificador) {
		nombre := fmt.Sprintf("%T", n)
		if completo, esCompleto := n.(NotificadorCompleto); esCompleto {
			fmt.Printf("✅ %s implementa NotificadorCompleto\n", nombre)
			completo.ValidarMensaje("test")
			completo.EnviarNotificacion("test@test.com", "test")
		} else {
			fmt.Printf("❌ %s NO implementa NotificadorCompleto\n", nombre)
		}

		if avanzado, esAvanzado := n.(NotificadorAvanzado); esAvanzado {
			fmt.Printf("🚀 %s implementa NotificadorAvanzado\n", nombre)
			stats := avanzado.ObtenerEstadisticas()
			fmt.Printf("   📊 Estadísticas: %v\n", stats)
		} else {
			fmt.Printf("⚠  %s NO implementa NotificadorAvanzado\n", nombre)
		}
		fmt.Println()
	}
	for _, n := range notificadores {
		verificarInterfaceCompuesta(n)
	}

	// 5. SERVICIO CON MÚLTIPLES NOTIFICADORES
	fmt.Println("\n📋 5. SERVICIO CON MÚLTIPLES NOTIFICADORES:")
	fmt.Println(sep)

	fmt.Println("📤 Enviando a TODOS los notificadores:")
	resultados := servicio.EnviarATodos("admin@empresa.com", "Sistema iniciado correctamente")
	for tipo, err := range resultados {
		if err != nil {
			fmt.Printf("   ❌ %s: %v\n", tipo, err)
		} else {
			fmt.Printf("   ✅ %s: Éxito\n", tipo)
		}
	}

	fmt.Println("\n📤 Enviando CON validación:")
	resultados = servicio.EnviarConValidacion("usuario@empresa.com", "Mensaje validado")
	for tipo, err := range resultados {
		if err != nil {
			fmt.Printf("   ❌ %s: %v\n", tipo, err)
		} else {
			fmt.Printf("   ✅ %s: Éxito\n", tipo)
		}
	}

	// 6. ESTADÍSTICAS Y RASTREABILIDAD
	fmt.Println("\n📋 6. ESTADÍSTICAS Y RASTREABILIDAD:")
	fmt.Println(sep)
	for _, n := range notificadores {
		if rastreador, implementa := n.(Rastreador); implementa {
			nombre := fmt.Sprintf("%T", n)
			stats := rastreador.ObtenerEstadisticas()
			fmt.Printf("📊 Estadísticas de %s: %v\n", nombre, stats)
		}
	}

	// Resumen final
	fmt.Println("\n🎯 CONCEPTOS DEMOSTRADOS:")
	fmt.Println(sep)
	conceptos := []string{
		"✅ Definición de interfaces simples y compuestas",
		"✅ Implementación implícita de interfaces",
		"✅ Polimorfismo con múltiples implementaciones",
		"✅ Type assertions para verificar capacidades",
		"✅ Type switches para lógica específica por tipo",
		"✅ Composición de interfaces",
		"✅ Uso práctico de interfaces en arquitectura de servicios",
	}
	for _, concepto := range conceptos {
		fmt.Printf("   %s\n", concepto)
	}
	fmt.Println("\n🎊 ¡Ejemplo de interfaces completado!")
}
