package utils

import (
	"encoding/json"
	"general"
	"kernel/globals"
	"log/slog"
)

func ValidarEspacioMemoria(proceso globals.ProcesoMemoria) bool {
	mensaje, err := json.Marshal(proceso) // codifica para mandar el espacio a memoria
	if err != nil {
		slog.Error("Error codificando mensaje.")
		return false
	}

	respMemoriaJson, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, mensaje, "verificarMemoria")

	if err != nil {
		slog.Debug("No hay espacio suficiente en memoria para almacenar al proceso PID:", "pid", proceso.PID)
		return false
	}

	var respuesta struct {
		Status string `json:"status"`
	}

	err = json.Unmarshal(respMemoriaJson, &respuesta)
	if err != nil {
		slog.Error("Fallo al decodificar la respuesta de memoria para crear el proceso con PID:", "pid", proceso.PID)
		return false
	}

	if respuesta.Status == "OK" {
		slog.Debug("Memoria disponible confirmada para el proceso PID:", "pid", proceso.PID)
		return true
	} else {
		slog.Warn("No hay memoria suficiente para el proceso PID:", "pid", proceso.PID)
		return false
	}

}

// Syscall exit
func LiberarMemoria(p globals.ProcesoMemoria) bool {
	body, _ := json.Marshal(p)
	resp, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, body, "finalizarProceso")

	if err != nil {
		slog.Error("Error al liberar memoria", "PID", p.PID)
		return false
	}

	var r struct{ Status string }
	json.Unmarshal(resp, &r)

	if r.Status == "OK" {
		slog.Debug("Memoria liberada para PID:", "PID", p.PID)
		return true
	}

	return false
}

// Esta funcion Valida el espacio Libre en memoria para pasar los procesos de NEW a READY
//func ChequeoMemoria() {
//	if len(globals.ProcesosNew.Procesos) > 0 && !globals.PlaniLargoPlazoPausado { // cuando es el primer proceso
//
//		proceso := globals.ProcesosNew.Procesos[0]
//
//		var procesoAEnviarAMemoria globals.ProcesoMemoria
//		procesoAEnviarAMemoria.PID = proceso.PID
//		procesoAEnviarAMemoria.Tamanio = proceso.Tamanio
//
//		// validar que hay espacio disponible en memoria
//		hayEspacioDisponible := ValidarEspacioMemoria(procesoAEnviarAMemoria)
//
//		switch globals.ServerConfig.Ready_ingress_algorithm {
//		case FIFO:
//			// Si hay espacio disponible
//			if hayEspacioDisponible {
//				// Sacar de cola NEW el proceso
//				globals.ProcesosNew.Procesos = globals.ProcesosNew.Procesos[1:]
//				slog.Info("El proceso con el PID " + strconv.Itoa(proceso.PID) + "fue sacado de la cola NEW")
//
//				// Encolar en READY
//				AgregarACola(proceso, globals.Ready)
//
//				slog.Debug("El proceso con PID " + strconv.Itoa(proceso.PID) + "fue removido de NEW y pasado a READY")
//			} else {
//				slog.Debug("No hay espacio suficiente para que el proceso pase a READY")
//			}
//		case PMCP: // TODO
//
//		}
//
//	} else {
//	}
//
//}
