package utils

import (
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	"net/http"
)

// CheckInterrupt consulta al Kernel si hay una interrupcion para el proceso p
// y limpia la TLB si corresponde.
func RecibirInterrupcion(w http.ResponseWriter, r *http.Request) {
	var data struct {
		PID int `json:"pid"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		slog.Error("Error al decodificar interrupcion", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	globals.InterruptMutex.Lock()
	globals.Interrupciones[data.PID] = true
	globals.InterruptMutex.Unlock()

	slog.Info("## Llega interrupcion al puerto Interrupt")

	respuesta := struct {
		Status string `json:"status"`
	}{Status: "OK"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

func CheckInterrupt(pid int, pc int) bool {
	globals.InterruptMutex.Lock()
	interrumpido := globals.Interrupciones[pid]
	if interrumpido {
		delete(globals.Interrupciones, pid)
	}
	globals.InterruptMutex.Unlock()

	if interrumpido {
		payload := map[string]interface{}{
			"pid":    pid,
			"pc":     pc,
			"motivo": "INTERRUPCION",
		}

		jsonData, err := json.Marshal(payload)
		if err != nil {
			slog.Error("Error al serializar interrupcion", "error", err)
			return true
		}

		_, err = general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "respuestaCPU")
		if err != nil {
			slog.Error("Error al enviar interrupcion al Kernel", "error", err)
		}
		slog.Info(fmt.Sprintf("## PID: %d - Interrupcion procesada - PC: %d", pid, pc))
		LimpiarTLB(pid)
		LimpiarCache(pid)
		return true
	}
	return false
}
