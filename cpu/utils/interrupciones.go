package utils

import (
	"cpu/globals"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

// CheckInterrupt consulta al Kernel si hay una interrupción para el proceso p
// y limpia la TLB si corresponde.
func CheckInterrupt(p globals.Proceso) bool {
	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/interrupt?pid=%d", ip, port, p.PID)

	resp, err := http.Get(url)
	if err != nil {
		slog.Error("Error al consultar interrupción al Kernel", "error", err)
		return false
	}
	defer resp.Body.Close()

	var resultado struct {
		HayInterrupcion bool `json:"interrupcion"`
	}

	err = json.NewDecoder(resp.Body).Decode(&resultado)
	if err != nil {
		slog.Error("Error al decodificar respuesta de interrupción", "error", err)
		return false
	}

	if resultado.HayInterrupcion {
		slog.Info(fmt.Sprintf("## Llega interrupción al puerto Interrupt - PID: %d", p.PID))
		LimpiarTLB(p.PID)
		LimpiarCache(p.PID)
		return true
	}

	return false
}
