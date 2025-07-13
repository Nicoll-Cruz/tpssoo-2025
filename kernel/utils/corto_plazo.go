package utils

import (
	"fmt"
	"kernel/globals"
	"log/slog"
	"sort"
	"time"
)

func EjecutarPlanificadorCortoPlazo() {
	for {
		globals.MutexColas.Lock()

		if len(globals.ProcesosReady.Procesos) > 0 {
			var procesoSeleccionado *globals.PCB

			switch globals.ServerConfig.Sheduler_algorithm {
			case "FIFO":
				procesoSeleccionado = globals.ProcesosReady.Procesos[0]

			case "SJF":
				procesoSeleccionado = ProcesoConMenorEstimada(globals.ProcesosReady.Procesos)

			case "SRT":
				procesoSeleccionado = procesoConMenorTiempoRestante(globals.ProcesosReady.Procesos)
				//Acá se podría implementar desalojo si hay uno ejecutando con mayor tiempo
			}

			// Mover a EXEC
			QuitarDeCola(&globals.ProcesosReady, procesoSeleccionado.PID)
			CambiarEstadoProceso(procesoSeleccionado, globals.Exec)
			AgregarACola(procesoSeleccionado, globals.Exec)

			slog.Info(fmt.Sprintf("Proceso PID %d seleccionado por %s", procesoSeleccionado.PID, globals.ServerConfig.Sheduler_algorithm))
		} else {
			slog.Info(fmt.Sprintf("No Hay procesos pendientes a ejecutarse"))
		}

		globals.MutexColas.Unlock()
		time.Sleep(300 * time.Millisecond)
	}
}

func procesoConMenorTiempoRestante(lista []*globals.PCB) *globals.PCB {
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].TiempoRestante < lista[j].TiempoRestante
	})
	return lista[0]
}

func ProcesoConMenorEstimada(lista []*globals.PCB) *globals.PCB {
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].DuracionEstimada < lista[j].DuracionEstimada
	})
	return lista[0]
}

func ActualizarEstimacionSJF(proceso *globals.PCB, rafagaReal float64) {
	α := globals.ServerConfig.Alpha
	proceso.DuracionEstimada = α*rafagaReal + (1-α)*proceso.DuracionEstimada

	slog.Debug(fmt.Sprintf("SJF - PID %d nueva estimación: %.2f", proceso.PID, proceso.DuracionEstimada))
}

func EvaluarDesalojoNuevoProceso(procesoNuevo *globals.PCB) {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	if len(globals.ProcesosExec.Procesos) == 0 {
		return // no hay nada en ejecución
	}

	actual := globals.ProcesosExec.Procesos[0] // suponiendo 1 CPU

	if procesoNuevo.TiempoRestante() < actual.TiempoRestante() {
		slog.Info(fmt.Sprintf("🔄 SRT - Desalojando PID %d por ingreso de PID %d", actual.PID, procesoNuevo.PID))

		// Mover actual a READY
		QuitarDeCola(&globals.ProcesosExec, actual.PID)
		CambiarEstadoProceso(actual, globals.Ready)
		AgregarACola(actual, globals.Ready)

		// Mover nuevo proceso a EXEC
		QuitarDeCola(&globals.ProcesosReady, procesoNuevo.PID)
		CambiarEstadoProceso(procesoNuevo, globals.Exec)
		AgregarACola(procesoNuevo, globals.Exec)

		// Podés comunicar este cambio al módulo CPU si es necesario
	}
}
