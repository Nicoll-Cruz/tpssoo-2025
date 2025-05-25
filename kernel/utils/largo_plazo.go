package utils

import (
	//"encoding/json"
	//"fmt"
	"bufio"
	"strconv"
	"kernel/globals"
	"log/slog"
	//"net/http"
	"os"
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
	slog.Info("Estado del proceso " + strconv.Itoa(proceso.PID) + " cambio a " + nuevoEstado.String())
}


func IniciarPlanificadorLargoPlazo() {

	globals.PlaniLargoPlazoPausado = true
	slog.Debug("El Planificador de largo plazo frenado")

	bufio.NewReader(os.Stdin).ReadBytes('\n') // espera Enter para iniciar planificador

	globals.PlaniLargoPlazoPausado = false
	slog.Debug("El Planificador de largo plazo iniciado")

}


func ValidarNew() {

}
