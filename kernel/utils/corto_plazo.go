package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"net/http"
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

		case "SJF", "SRT":
			elegido = ready[0]
			for _, p := range ready {
				if p.DuracionEstimada < elegido.DuracionEstimada {
					elegido = p
				}
			}
		}

		// Intentar obtener una CPU disponible
		cpu, hayDisponible := ObtenerCPUDisponible()
		if hayDisponible {

			cpu.ProcesoActual = elegido
			globals.MutexColas.Lock()
			CambiarEstadoProceso(elegido, globals.Exec)
			globals.MutexColas.Unlock()
			EnviarACPU(elegido, cpu)
			slog.Info(fmt.Sprintf("PCP [%s] - PID %d enviado a CPU %d",
				globals.ServerConfig.Sheduler_algorithm, elegido.PID, cpu.ID))

		} else if globals.ServerConfig.Sheduler_algorithm == "SRT" && len(exec) > 0 {

			// Lógica de desalojo para SRT cuando no hay CPUs disponibles
			for _, actual := range exec {

				if elegido.DuracionEstimada < TiempoRestante(actual) {
					slog.Info(fmt.Sprintf("SRT - Desalojo: PID %d (%.2fs) reemplaza a PID %d (%.2fs)",
						elegido.PID, elegido.DuracionEstimada,
						actual.PID, TiempoRestante(actual),
					))

					InterrumpirCPU(actual, elegido)
				}
			}
		}

		globals.MutexColas.Unlock()
		time.Sleep(300 * time.Millisecond)
	}
}

func InterrumpirCPU(actual *globals.PCB, elegido *globals.PCB) {

	globals.MutexCPUs.Lock()
	cpu := BuscarCPUPorProceso(actual)

	// Interrumpir el proceso en ejecución y esperar respuesta
	interrupcionBody := map[string]interface{}{
		"PID":   actual.PID,
		"CPUID": cpu.ID,
	}

	jsonData, _ := json.Marshal(interrupcionBody)

	// Enviar interrupción y esperar respuesta sincrónica
	resp, err := general.EnviarMensaje(cpu.IP, cpu.PUERTO, jsonData,"checkInterrupt") //http.Post("http://CPU_IP/interrupt", "application/json", bytes.NewBuffer(jsonData))
	/* if err != nil {
		slog.Error("Error enviando interrupción a CPU", "error", err)
		globals.MutexCPUs.Unlock()
		return
	}
	defer resp.Close() */
	var respuesta struct {
		Status string `json:"status"`
	}
	err = json.Unmarshal(resp, &respuesta)
	if err != nil {
		slog.Error("Error al interpretar respuesta de interrupción", "error", err)
		globals.MutexCPUs.Unlock()
		return
	}
	
	// Verificar que la CPU aceptó la interrupción
	if respuesta.Status == "OK"{
		// CPU aceptó la interrupción
		cpu.ProcesoActual = elegido
		globals.MutexColas.Lock()
		CambiarEstadoProceso(elegido, globals.Exec)
		globals.MutexColas.Unlock()

		globals.MutexCPUs.Unlock()

		// Enviar el nuevo proceso a la CPU
		EnviarACPU(elegido, cpu)
		slog.Info(fmt.Sprintf("Interrumpiendo PID %d y enviando PID %d a CPU %d",
			actual.PID, elegido.PID, cpu.ID))
	} else {
		slog.Error("CPU rechazó la interrupción", "status", respuesta.Status)
		globals.MutexCPUs.Unlock()
	}
}

func BuscarCPUPorProceso(proceso *globals.PCB) *globals.CPU {
	for _, cpu := range globals.CPUs {
		if cpu.ProcesoActual == proceso {
			return cpu
		}
	}
	return nil
}

// agregue el cpuid
func HandlerDevolucionCPU(w http.ResponseWriter, r *http.Request) {
	var data struct {
		PID        int
		PC         int
		CPUID      int
		Motivo     string
		RafagaReal float64
	}
	json.NewDecoder(r.Body).Decode(&data)

	proceso := BuscarPCB(data.PID)

	// Liberar la CPU
	LiberarCPU(data.CPUID)

	if globals.ServerConfig.Sheduler_algorithm == "SJF" || globals.ServerConfig.Sheduler_algorithm == "SRT" {
		ActualizarEstimacionSJF(proceso, data.RafagaReal)
	}

	switch data.Motivo {
	case "IO":
		if globals.ServerConfig.Sheduler_algorithm == "SJF" || globals.ServerConfig.Sheduler_algorithm == "SRT" {
			ActualizarEstimacionSJF(proceso, data.RafagaReal)
		}
		globals.MutexColas.Lock()
		CambiarEstadoProceso(proceso, globals.Blocked)
		globals.MutexColas.Unlock()

	case "EXIT":
		FinalizarProceso(proceso)

	case "DESALOJO":
		globals.MutexColas.Lock()
		CambiarEstadoProceso(proceso, globals.Ready)
		globals.MutexColas.Unlock()
	}
}
