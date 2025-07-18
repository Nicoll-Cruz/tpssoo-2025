package utils

import (
	//"encoding/json"
	"bufio"
	"fmt"
	"kernel/globals"
	"log/slog"
	"sort"
	"time"

	//"net/http"
	"os"
)

func IniciarPlanificadorLargoPlazo() {

	globals.PlaniLargoPlazoPausado = true
	slog.Debug("El Planificador de largo plazo pausado")

	bufio.NewReader(os.Stdin).ReadBytes('\n') // espera Enter para iniciar planificador

	globals.PlaniLargoPlazoPausado = false
	slog.Debug("El Planificador de largo plazo iniciado")

}

func EjecutarPlanificadorLargoPlazo() {
	for {
		globals.MutexColas.Lock()

		IntentarInicializarProcesos()

		globals.MutexColas.Unlock()
		time.Sleep(500 * time.Millisecond)
	}
}

func IntentarInicializarProcesos() {
	if len(globals.ProcesosSuspReady.Procesos) > 0 {
		ProcesarSuspReady()
	}

	if len(globals.ProcesosSuspReady.Procesos) == 0 && len(globals.ProcesosNew.Procesos) > 0 {
		ProcesarProcesosNew()
	}
}

func ProcesarSuspReady() {

	candidatos := ObtenerCandidatosOrdenadosLargoPlazo(globals.ProcesosSuspReady.Procesos)

	for _, proceso := range candidatos {
		if intentarMoverProceso(proceso) {
			slog.Info(fmt.Sprintf("Proceso PID %d pasó de SUSP.READY a READY", proceso.PID))
		} else {
			slog.Debug(fmt.Sprintf("Proceso PID %d permanece en SUSP.READY esperando memoria", proceso.PID))
			break // Si no hay memoria, los siguientes tampoco podrán entrar
		}
	}
}

func ProcesarProcesosNew() {
	candidatos := ObtenerCandidatosOrdenadosLargoPlazo(globals.ProcesosNew.Procesos)

	for _, proceso := range candidatos {
		if intentarMoverProceso(proceso) {
			slog.Info(fmt.Sprintf("Proceso PID %d pasó de NEW a READY", proceso.PID))
		} else {
			slog.Debug(fmt.Sprintf("Proceso PID %d permanece en NEW esperando memoria", proceso.PID))
			break
		}
	}
}

func ObtenerCandidatosOrdenadosLargoPlazo(procesos []*globals.PCB) []*globals.PCB {
	var candidatos []*globals.PCB

	switch globals.ServerConfig.Ready_ingress_algorithm {
	case FIFO:
		candidatos = procesos
	case PMCP:
		candidatos = make([]*globals.PCB, len(procesos))
		copy(candidatos, procesos)
		sort.Slice(candidatos, func(i, j int) bool {
			return candidatos[i].Tamanio < candidatos[j].Tamanio
		})
	default:
		slog.Warn(fmt.Sprintf("Algoritmo no reconocido: %s", globals.ServerConfig.Ready_ingress_algorithm))
		candidatos = procesos
	}

	return candidatos
}

func intentarMoverProceso(proceso *globals.PCB) bool {
	mem := globals.ProcesoMemoria{
		PID:        proceso.PID,
		Tamanio:    proceso.Tamanio,
		NombreArch: proceso.NombreArchivo,
	}

	if ValidarEspacioMemoria(mem) {
		//globals.MutexColas.Lock()
		CambiarEstadoProceso(proceso, globals.Ready)

		/*
			if proceso.EstadoActual == globals.SuspReady {
				// Informar a Memoria que debe mover de swap a RAM
				body := map[string]int{"PID": proceso.PID}
				bodyBytes, _ := json.Marshal(body)
				_, err := general.EnviarMensaje(
					globals.ServerConfig.Ip_memory,
					globals.ServerConfig.Port_memory,
					bodyBytes,
					"desuspenderProceso",
				)

				if err != nil {
					slog.Error(fmt.Sprintf("Error al enviar a swap - PID %d: %v", proceso.PID, err))
				}

				slog.Info(fmt.Sprintf("## (%d) - Enviado a swap", proceso.PID))
			}
		*/
		//globals.MutexColas.Unlock()

		return true
	}

	return false
}

func CrearProceso(tamanio int, NombreArch string) *globals.PCB {
	pid := globals.ObtenerPID()

	PCB := &globals.PCB{
		PID:           pid,
		PC:            0,
		EstadoActual:  globals.New,
		NombreArchivo: NombreArch,
		Tamanio:       tamanio,
		MEyMT: [7]globals.MetEstadoYTiempo{
			0: {
				Estado:    globals.New,
				Tiempo:    0,
				CantVeces: 1,
			},
			// Los otros 6 elementos quedan con valores por defecto (Estado: "", Tiempo: 0, CantVeces: 0)
		},
		DuracionEstimada:    globals.ServerConfig.Initial_estimate,
		UltimaRafagaReal:    0,
		TiempoEntradaEstado: time.Now().UnixMilli(),
	}

	//Agregar proceso a la cola NEW y a la cola de procesos
	AgregarACola(PCB, globals.New)

	slog.Info(fmt.Sprintf("## (%d) - Se crea el proceso - Estado: NEW", pid))

	return PCB
}

func FinalizarProceso(proceso *globals.PCB) {

	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	// Liberar memoria
	procesoMemoria := globals.ProcesoMemoria{PID: proceso.PID, Tamanio: proceso.Tamanio}
	if !LiberarMemoria(procesoMemoria) {
		slog.Warn(fmt.Sprintf("No se pudo liberar memoria para el proceso PID %d", proceso.PID))
	}

	//globals.MutexColas.Lock()
	CambiarEstadoProceso(proceso, globals.Exit)
	//globals.MutexColas.Unlock()

	// Imprimir métricas finales
	slog.Info(fmt.Sprintf("## Finaliza el proceso <%d>", proceso.PID))
	for estado, metrica := range proceso.MEyMT {
		slog.Info(fmt.Sprintf("## (%d) - Métricas de estado: %s → %dms, %d ciclo(s)",
			proceso.PID, globals.Estado(estado).String(), metrica.Tiempo, metrica.CantVeces))
	}

	// Aca tiene que replanificar
	IntentarInicializarProcesos()
}
