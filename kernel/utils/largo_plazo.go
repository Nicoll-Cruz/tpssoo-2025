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

		if len(globals.ProcesosSuspReady.Procesos) > 0 {
			proceso := globals.ProcesosSuspReady.Procesos[0]
			mem := globals.ProcesoMemoria{
				PID:        proceso.PID,
				Tamanio:    proceso.Tamanio,
				NombreArch: proceso.NombreArchivo,
			}
			if ValidarEspacioMemoria(mem) {
				QuitarDeCola(&globals.ProcesosSuspReady, proceso.PID)
				AgregarACola(proceso, globals.Ready)
			} else {
				slog.Debug(fmt.Sprintf("Proceso PID %d permanece en SUSP.READY esperando memoria", proceso.PID))
			}
		}

		if len(globals.ProcesosSuspReady.Procesos) == 0 && len(globals.ProcesosNew.Procesos) > 0 {
			var candidatos []*globals.PCB
			switch globals.ServerConfig.Ready_ingress_algorithm {
			case FIFO:
				candidatos = globals.ProcesosNew.Procesos
			case PMCP:
				candidatos = make([]*globals.PCB, len(globals.ProcesosNew.Procesos))
				copy(candidatos, globals.ProcesosNew.Procesos)
				sort.Slice(candidatos, func(i, j int) bool {
					return candidatos[i].Tamanio < candidatos[j].Tamanio
				})
			}

			for _, proceso := range candidatos {
				mem := globals.ProcesoMemoria{
					PID:        proceso.PID,
					Tamanio:    proceso.Tamanio,
					NombreArch: proceso.NombreArchivo,
				}
				if ValidarEspacioMemoria(mem) {
					QuitarDeCola(&globals.ProcesosNew, proceso.PID)
					AgregarACola(proceso, globals.Ready)
				} else {
					slog.Debug(fmt.Sprintf("No hay espacio suficiente para el proceso PID %d", proceso.PID))
					break
				}
			}
		}

		globals.MutexColas.Unlock()
		time.Sleep(500 * time.Millisecond)
	}
}

func CrearProceso(nuevoPID int, tamanio int, NombreArch string) *globals.PCB {
	PCB := &globals.PCB{
		PID:           nuevoPID,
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
		DuracionEstimada: globals.ServerConfig.Initial_estimate,
		UltimaRafagaReal: 0,
	}

	//Agregar proceso a la cola NEW y a la cola de procesos
	AgregarACola(PCB, globals.New)
	return PCB
}

func FinalizarProceso(proceso *globals.PCB) {

	globals.MutexColas.Lock()

	// Liberar memoria
	procesoMemoria := globals.ProcesoMemoria{PID: proceso.PID, Tamanio: proceso.Tamanio}
	if !LiberarMemoria(procesoMemoria) {
		slog.Warn(fmt.Sprintf("No se pudo liberar memoria para el proceso PID %d", proceso.PID))
	}

	// Sacar de la cola de exec
	QuitarDeCola(&globals.ProcesosExec, proceso.PID)

	// Cambiar estado y agregar a EXIT
	CambiarEstadoProceso(proceso, globals.Exit)
	AgregarACola(proceso, globals.Exit)

	// Imprimir métricas finales
	slog.Info(fmt.Sprintf("## (%d) - Finaliza el proceso", proceso.PID))
	for estado, metrica := range proceso.MEyMT {
		slog.Info(fmt.Sprintf("## (%d) - Métricas de estado: %s → %dms, %d ciclo(s)", proceso.PID, globals.Estado(estado).String(), metrica.Tiempo, metrica.CantVeces))
	}
	// Aca tiene que replanificar
	IntentarInicializarProcesos()

	globals.MutexColas.Lock() //Unlock?

}

// esto revisar porque hace lo mismo que el planificador
func IntentarInicializarProcesos() {
	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	// PRIORIDAD → SUSP.READY
	if len(globals.ProcesosSuspReady.Procesos) > 0 {
		proceso := globals.ProcesosSuspReady.Procesos[0]
		mem := globals.ProcesoMemoria{
			PID:        proceso.PID,
			Tamanio:    proceso.Tamanio,
			NombreArch: proceso.NombreArchivo,
		}

		if ValidarEspacioMemoria(mem) {
			QuitarDeCola(&globals.ProcesosSuspReady, proceso.PID)
			AgregarACola(proceso, globals.Ready)
			slog.Info(fmt.Sprintf("Replanificación inmediata - PID %d pasó de SUSP.READY a READY", proceso.PID))
		}
		return // No procesar NEW si hay SUSP.READY
	}

	// Si no hay SUSP.READY → evaluar NEW
	if len(globals.ProcesosNew.Procesos) > 0 {
		var candidatos []*globals.PCB

		switch globals.ServerConfig.Ready_ingress_algorithm {
		case FIFO:
			candidatos = globals.ProcesosNew.Procesos
		case PMCP:
			candidatos = make([]*globals.PCB, len(globals.ProcesosNew.Procesos))
			copy(candidatos, globals.ProcesosNew.Procesos)
			sort.Slice(candidatos, func(i, j int) bool {
				return candidatos[i].Tamanio < candidatos[j].Tamanio
			})
		}

		for _, p := range candidatos {
			mem := globals.ProcesoMemoria{
				PID:        p.PID,
				Tamanio:    p.Tamanio,
				NombreArch: p.NombreArchivo,
			}

			if ValidarEspacioMemoria(mem) {
				QuitarDeCola(&globals.ProcesosNew, p.PID)
				AgregarACola(p, globals.Ready)
				slog.Info(fmt.Sprintf("Replanificación inmediata - PID %d pasó de NEW a READY", p.PID))
			} else {
				slog.Debug(fmt.Sprintf("No hay espacio para PID %d", p.PID))
				break
			}
		}
	}
}
