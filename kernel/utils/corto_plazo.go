package utils

import (
	"encoding/json"
	"fmt"
	"kernel/globals"
	"net/http"

	"log/slog"
	// "sort"
	"time"
)

func EjecutarPlanificadorCortoPlazo() {
	for {
		globals.MutexColas.Lock()

		ready := globals.ProcesosReady.Procesos
		exec := globals.ProcesosExec.Procesos

		if len(ready) == 0 {
			globals.MutexColas.Unlock()
			time.Sleep(300 * time.Millisecond)
			continue
		}

		var elegido *globals.PCB

		switch globals.ServerConfig.Sheduler_algorithm {
		case "FIFO":
			elegido = ready[0]

		case "SJF":
			elegido = ready[0]
			for _, p := range ready {
				if p.DuracionEstimada < elegido.DuracionEstimada {
					elegido = p
				}
			}

		case "SRT": //es el mismo que SJF pero con desalojo, igual hay que ver cuando se desaloja uno guardar de estimado la diferencia con lo ejecutado
			elegido = ready[0]
			for _, p := range ready {
				if TiempoRestante(p) < TiempoRestante(elegido) {
					elegido = p
				}
			}
		}

		if len(exec) == 0 {

			CambiarEstadoProceso(elegido, globals.Exec)
			EnviarACPU(elegido)
			slog.Info(fmt.Sprintf("PCP [%s] - PID %d enviado a CPU (sin desalojo)", globals.ServerConfig.Sheduler_algorithm, elegido.PID))

		} else if globals.ServerConfig.Sheduler_algorithm == "SRT" {
			actual := exec[0] //Puede haber varios en ejecución por las múltiples CPUs, habria que hacer un for para todos los de exec, o para cada cpu

			if TiempoRestante(elegido) < TiempoRestante(actual) {
				slog.Info(fmt.Sprintf("SRT - Desalojo: PID %d (%.2fs) reemplaza a PID %d (%.2fs)",
					elegido.PID, TiempoRestante(elegido),
					actual.PID, TiempoRestante(actual),
				))

				// Interrumpir el proceso en ejecución
				http.Post("http://CPU_IP/interrupt", "application/json", nil)
			}
		}

		globals.MutexColas.Unlock()
		time.Sleep(300 * time.Millisecond)
	}

}

// creo que esto es de syscalls o utils, no de aca
func HandlerDevolucionCPU(w http.ResponseWriter, r *http.Request) {
	var data struct {
		PID        int
		PC         int
		Motivo     string
		RafagaReal float64
	}
	json.NewDecoder(r.Body).Decode(&data)

	proceso := BuscarPCB(data.PID)
	//QuitarDeCola(&globals.ProcesosExec, proceso.PID)

	if globals.ServerConfig.Sheduler_algorithm == "SJF" || globals.ServerConfig.Sheduler_algorithm == "SRT" {
		ActualizarEstimacionSJF(proceso, data.RafagaReal)
	}

	switch data.Motivo {
	case "IO":
		if globals.ServerConfig.Sheduler_algorithm == "SJF" || globals.ServerConfig.Sheduler_algorithm == "SRT" {
			ActualizarEstimacionSJF(proceso, data.RafagaReal)
		}
		CambiarEstadoProceso(proceso, globals.Blocked)

	case "EXIT":
		FinalizarProceso(proceso)

	case "DESALOJO":
		CambiarEstadoProceso(proceso, globals.Ready)
	}
}
