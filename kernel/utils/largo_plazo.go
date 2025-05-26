package utils

import (
	//"encoding/json"
	//"fmt"
	"bufio"
	"kernel/globals"
	"log/slog"
	"time"

	//"net/http"
	"os"
)

func CrearProceso(nuevoPID int, tamanio int) *globals.PCB {
	PCB := &globals.PCB{
		PID:                 nuevoPID,
		PC:                  0,
		EstadoActual:        globals.New,
		Tamanio:             tamanio,
		TiempoEntradaEstado: time.Now().UnixMilli(),
		MEyMT: [7]globals.MetEstadoYTiempo{
			0: {
				Estado:    globals.New,
				Tiempo:    0,
				CantVeces: 1,
			},
			// Los otros 6 elementos quedan con valores por defecto (Estado: "", Tiempo: 0, CantVeces: 0)
		},
	}

	//Agregar proceso a la cola NEW y a la cola de procesos
	AgregarACola(PCB, globals.New)

	return PCB
}

func IniciarPlanificadorLargoPlazo() {

	globals.PlaniLargoPlazoPausado = true
	slog.Debug("El Planificador de largo plazo frenado")

	bufio.NewReader(os.Stdin).ReadBytes('\n') // espera Enter para iniciar planificador

	globals.PlaniLargoPlazoPausado = false
	slog.Debug("El Planificador de largo plazo iniciado")

}

/*
func FinalizarProceso(proceso *globals.PCB) {
	if LiberaProcesoMemoria(proceso.PID) {
		// desencolar proceso


	}
}
*/
/*
func LiberaProcesoMemoria(proceso int) bool {

}
*/
