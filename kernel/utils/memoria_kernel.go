package utils

import (
	"encoding/json"
	"general"
	"kernel/globals"
	"log/slog"
)

func ValidarEspacioMemoria(proceso globals.ProcesoMemoria) bool {

	pcb := BuscarPCB(proceso.PID)
	if pcb == nil {
		slog.Warn("ValidarEspacioMemoria - Proceso no encontrado", "pid", proceso.PID)
		return false
	}

	var endpoint string
	switch pcb.EstadoActual {
	case globals.SuspReady:
		endpoint = "desuspenderProceso"
	case globals.New:
		endpoint = "verificarMemoria"
	default:
		slog.Warn("ValidarEspacioMemoria - Estado no válido para validación", "pid", proceso.PID, "estado", pcb.EstadoActual.String())
		return false
	}

	mensaje, err := json.Marshal(proceso) // codifica para mandar el espacio a memoria
	if err != nil {
		slog.Error("Error codificando mensaje.")
		return false
	}

	respMemoriaJson, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, mensaje, endpoint)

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
