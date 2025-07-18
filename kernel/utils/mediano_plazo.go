package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"time"
)

func IniciarTimerSuspension(proceso *globals.PCB) {

	time.Sleep(time.Duration(globals.ServerConfig.Suspension_time) * time.Millisecond)

	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	if proceso.EstadoActual == globals.Blocked {
		slog.Info(fmt.Sprintf("## (%d) - Suspendido por bloqueo prolongado", proceso.PID))

		//QuitarDeCola(globals.Blocked, proceso.PID)
		CambiarEstadoProceso(proceso, globals.SuspBlocked)

		// Informar a Memoria que debe mover a swap
		body := map[string]int{"PID": proceso.PID}
		bodyBytes, _ := json.Marshal(body)
		_, err := general.EnviarMensaje(
			globals.ServerConfig.Ip_memory,
			globals.ServerConfig.Port_memory,
			bodyBytes,
			"suspenderProceso",
		)
		if err != nil {
			slog.Error(fmt.Sprintf("Error al enviar a swap - PID %d: %v", proceso.PID, err))
		}

		slog.Info(fmt.Sprintf("## (%d) - Enviado a swap", proceso.PID))

		// Intentar reingreso de procesos
		IntentarInicializarProcesos()
	}
}
