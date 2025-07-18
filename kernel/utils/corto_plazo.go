package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"math"
	"net/http"
	"sort"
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

		candidatos := ObtenerCandidatosOrdenadosCortoPlazo(ready)
		procesosExec := ObtenerExecOrdenado(exec)

		i := 0
		for _, proceso := range candidatos {
			// Intentar obtener una CPU disponible
			cpu, hayDisponible := ObtenerCPUDisponible()
			if hayDisponible {

				cpu.ProcesoActual = proceso
				//globals.MutexColas.Lock()
				CambiarEstadoProceso(proceso, globals.Exec)
				//globals.MutexColas.Unlock()

				go EnviarACPU(proceso, cpu)
				slog.Debug(fmt.Sprintf("PCP [%s] - PID %d enviado a CPU %d",
					globals.ServerConfig.Sheduler_algorithm, proceso.PID, cpu.ID))

			} else if globals.ServerConfig.Sheduler_algorithm == "SRT" && len(procesosExec) > 0 {

				// Lógica de desalojo para SRT cuando no hay CPUs disponibles
				if proceso.DuracionEstimada < TiempoRestante(procesosExec[i]) {
					slog.Info(fmt.Sprintf("## (<%d>) SRT - Desalojado por algoritmo SJF/SRT",
						procesosExec[i].PID,
					))

					slog.Debug("SRT - Desalojo: PID %d (%.2fs) reemplaza a PID %d (%.2fs)",
						proceso.PID, proceso.DuracionEstimada,
						procesosExec[i].PID, TiempoRestante(procesosExec[i]))

					go InterrumpirCPU(procesosExec[0], proceso)
				}
				i++
			}
		}

		globals.MutexColas.Unlock()
		time.Sleep(300 * time.Millisecond)
	}
}

/*
	func ProcesarProcesosNew() {
		candidatos := ObtenerCandidatosOrdenadosLargoPlazo(globals.ProcesosNew.Procesos)

		for _, proceso := range candidatos {
			if intentarMoverProceso(proceso) {
				//slog.Info(fmt.Sprintf("Proceso PID %d pasó de NEW a READY", proceso.PID))
			} else {
				//slog.Debug(fmt.Sprintf("Proceso PID %d permanece en NEW esperando memoria", proceso.PID))
				break
			}
		}
	}
*/

func ObtenerCandidatosOrdenadosCortoPlazo(procesos []*globals.PCB) []*globals.PCB {
	var candidatos []*globals.PCB

	switch globals.ServerConfig.Ready_ingress_algorithm {
	case FIFO:
		candidatos = procesos
	case SJF, SRT:
		candidatos = make([]*globals.PCB, len(procesos))
		copy(candidatos, procesos)
		sort.Slice(candidatos, func(i, j int) bool {
			return int(candidatos[i].DuracionEstimada) < int(candidatos[j].DuracionEstimada)
		})
	default:
		slog.Warn(fmt.Sprintf("Algoritmo no reconocido: %s", globals.ServerConfig.Ready_ingress_algorithm))
		candidatos = procesos
	}

	return candidatos
}

func ObtenerExecOrdenado(procesos []*globals.PCB) []*globals.PCB {

	candidatos := make([]*globals.PCB, len(procesos))
	copy(candidatos, procesos)
	sort.Slice(candidatos, func(i, j int) bool {
		return int(candidatos[i].DuracionEstimada) > int(candidatos[j].DuracionEstimada)
	})
	return candidatos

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
	resp, err := general.EnviarMensaje(cpu.IP, cpu.PUERTO, jsonData, "checkInterrupt") //http.Post("http://CPU_IP/interrupt", "application/json", bytes.NewBuffer(jsonData))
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
	if respuesta.Status == "OK" {
		// CPU aceptó la interrupción
		cpu.ProcesoActual = elegido
		//globals.MutexColas.Lock()
		CambiarEstadoProceso(elegido, globals.Exec)
		//globals.MutexColas.Unlock()

		globals.MutexCPUs.Unlock()

		// Enviar el nuevo proceso a la CPU
		go EnviarACPU(elegido, cpu)
		slog.Debug(fmt.Sprintf("Interrumpiendo PID %d y enviando PID %d a CPU %d",
			actual.PID, elegido.PID, cpu.ID))
	} else {
		slog.Warn("CPU rechazó la interrupción", "status", respuesta.Status)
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

	/*if globals.ServerConfig.Sheduler_algorithm == "SJF" || globals.ServerConfig.Sheduler_algorithm == "SRT" {
		ActualizarEstimacionSJF(proceso, data.RafagaReal)
	}*/

	switch data.Motivo {
	case "IO":
		globals.MutexColas.Lock()
		if globals.ServerConfig.Sheduler_algorithm == "SJF" || globals.ServerConfig.Sheduler_algorithm == "SRT" {
			ActualizarEstimacionSJF(proceso, data.RafagaReal)
		}
		CambiarEstadoProceso(proceso, globals.Blocked)
		globals.MutexColas.Unlock()

	case "EXIT":
		FinalizarProceso(proceso)

	case "DESALOJO":
		globals.MutexColas.Lock()
		proceso.DuracionEstimada -= TiempoEjecutado(proceso)
		CambiarEstadoProceso(proceso, globals.Ready)
		globals.MutexColas.Unlock()
	}
}

////////////////////////* CALCULO SJF *////////////////////////

// Metodo que calcula el tiempo restante
func TiempoEjecutado(p *globals.PCB) float64 {
	for _, metrica := range p.MEyMT {
		if metrica.Estado == globals.Exec {
			return float64(time.Now().UnixMilli() - p.TiempoEntradaEstado) /// 1e6 // Division por milisegundos
		}
	}
	return 0
}

func TiempoRestante(p *globals.PCB) float64 {
	return math.Max(0, p.DuracionEstimada-TiempoEjecutado(p))
}

func ActualizarEstimacionSJF(p *globals.PCB, rafagaReal float64) {
	alpha := globals.ServerConfig.Alpha
	anterior := p.DuracionEstimada
	nueva := alpha*rafagaReal + (1-alpha)*anterior
	p.DuracionEstimada = nueva

	slog.Debug(fmt.Sprintf("Estimación actualizada - PID %d: R(n)=%.2f | Est(n)=%.2f → Est(n+1)=%.2f",
		p.PID, rafagaReal, anterior, nueva))
}
