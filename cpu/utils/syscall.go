package utils

import (
	//"net/http"
	"bytes"
	"cpu/globals"

	//"cpu/utils"
	"encoding/json"
	"fmt"

	//"general"
	"log/slog"
	"net/http"
	"strconv"
	//"strings"
	//"time"
	//"io"
	//"ciclo_instruccion"
)

func SyscallIO(p globals.Proceso, tiempo int) {
	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/io", ip, port)

	payload := map[string]interface{}{
		"pid":    p.PID,
		"tiempo": tiempo,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Error al serializar JSON para syscall IO", "error", err)
		return
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al hacer POST de syscall IO al Kernel", "error", err)
		return
	}
	defer resp.Body.Close()

	slog.Info("Syscall IO enviada al Kernel", "PID", p.PID, "tiempo", tiempo)
}
