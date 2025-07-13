package utils

import (
	//"encoding/json"
	"bufio"
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"sort"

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

		// Priorizar SUSP.READY
		if len(globals.ProcesosSuspReady.Procesos) > 0 {
			proceso := globals.ProcesosSuspReady.Procesos[0]
			if ValidarEspacioMemoria(globals.ProcesoMemoria{PID: proceso.PID, Tamanio: proceso.Tamanio}) {
				QuitarDeCola(&globals.ProcesosSuspReady, proceso.PID)
				AgregarACola(proceso, globals.Ready)
			}
		}

		// Evaluar NEW si no hay SUSP.READY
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

			for _, proceso := range candidatos {
				if ValidarEspacioMemoria(globals.ProcesoMemoria{PID: proceso.PID, Tamanio: proceso.Tamanio}) {
					QuitarDeCola(&globals.ProcesosNew, proceso.PID)
					AgregarACola(proceso, globals.Ready)
				} else {
					slog.Debug("No hay espacio suficiente para el proceso PID:", "PID", proceso.PID)
					break
				}
			}
		}

	}

}

func FinalizarProceso(proceso *globals.PCB) {
	// Liberar memoria
	procesoMemoria := globals.ProcesoMemoria{PID: proceso.PID, Tamanio: proceso.Tamanio}
	if !LiberarMemoria(procesoMemoria) {
		slog.Warn(fmt.Sprintf("⚠️ No se pudo liberar memoria para el proceso PID %d", proceso.PID))
	}

	// Sacar de la cola de exec
	QuitarDeCola(&globals.ProcesosExec, proceso.PID)

	// Cambiar estado y agregar a EXIT
	CambiarEstadoProceso(proceso, globals.Exit)
	AgregarACola(proceso, globals.Exit)

	// Imprimir métricas finales
	slog.Info(fmt.Sprintf("## (%d) - Finaliza el proceso", proceso.PID))
	for estado, metrica := range proceso.MEyMT {
		slog.Info(fmt.Sprintf("## (%d) - Métricas de estado: %s → %dms, %d ciclo(s)", proceso.PID, estado.String(), metrica.Tiempo, metrica.Repeticiones))
	}
}

func LiberarMemoria(p globals.ProcesoMemoria) bool {
	body, _ := json.Marshal(p)
	resp, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, body, "/liberar")

	if err != nil {
		slog.Error("❌ Error al liberar memoria", "PID", p.PID)
		return false
	}

	var r struct{ Status string }
	json.Unmarshal(resp, &r)

	if r.Status == "OK" {
		slog.Debug("✅ Memoria liberada para PID:", "PID", p.PID)
		return true
	}

	return false
}
