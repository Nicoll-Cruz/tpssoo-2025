package utils

import (
	//"encoding/json"
	//"fmt"
	"kernel/globals"
	//"log/slog"
	//"net/http"
	//"os"
	//"strconv"
)

func CrearProceso(nuevoPID int, tamanio int) *globals.PCB {
	PCB := &globals.PCB{
		PID:          nuevoPID,
		PC:           0,
		EstadoActual: globals.New,
		Tamanio:      tamanio,
		MEyMT: [7]globals.MetEstadoYTiempo{
			0: {
				Estado:    globals.New,
				Tiempo:    0,
				CantVeces: 1,
			},
			// Los otros 6 elementos quedan con valores por defecto (Estado: "", Tiempo: 0, CantVeces: 0)
		},
	}
	return PCB
}

func CambiarEstadoProceso(proceso *globals.PCB, nuevoEstado globals.Estado) {
	proceso.EstadoActual = nuevoEstado
	//actualizar el tiempo y la cantidad de veces que estuvo en ese estado

}
