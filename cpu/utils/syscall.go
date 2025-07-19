package utils

import (
	"bytes"
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log"
	"log/slog"
	"net/http"
	"strconv"
)

func SyscallIO(p globals.PedidoDeInstruccion, instruccion string, parametros []string) {
	slog.Info(fmt.Sprintf("## (%d) - Solicitó syscall: IO", p.PID))

	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/syscall", ip, port)

	payload := map[string]interface{}{
		"pid":         p.PID,
		"instruccion": instruccion, //sirve tambien como motivo
		"parametros":  parametros,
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

}

func SyscallInitProc(pidLlamador int, instruccion string, parametros []string) {
	slog.Info(fmt.Sprintf("## (%d) - Solicitó syscall: INIT_PROC", pidLlamador))

	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/syscall", ip, port)

	var payload struct {
		PID  int `json:"pid"`
		Instruccion string `json:"instruccion"`
		Parametros []string `json:"parametros"`
	}
	payload.PID =pidLlamador
	payload.Instruccion = instruccion
	payload.Parametros = parametros

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al enviar INIT_PROC al Kernel", "error", err)
		return
	}
	defer resp.Body.Close()

}

// le solicita a la memoria, junto al PID que lo solicitó, que haga un Dump del proceso
func SyscallDumpMemory(pid int, instruccion string, parametros []string) {
	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/syscall", ip, port)

	payload := map[string]interface{}{
		"pid_llamador": pid,
		"instruccion":  instruccion,
		"tamanio":      parametros,
	}

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al enviar DUMP_MEMORY al Kernel", "error", err)
		return
	}
	defer resp.Body.Close()

	// Si todo va bien, el proceso se desbloquea. Si no, va a EXIT (eso lo resuelve Kernel)
	slog.Info(fmt.Sprintf("## (%d) - Solicitó syscall: DUMP_MEMORY", pid))
}

func SyscallExit(pid int, instruccion string, parametros []string) error {

	payload := map[string]interface{}{
		"pid_llamador": pid,
		"instruccion":  instruccion,
		"tamanio":      parametros,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "syscall")
	if err != nil {
		return err
	}
	var respuesta struct {
		Mensaje string `json:"mensaje"`
	}
	err = json.Unmarshal(resp, &respuesta)
	if respuesta.Mensaje == "OK" {
		slog.Info("Proceso terminado correctamente")
	}
	log.Printf("Syscall EXIT enviada al Kernel para el PID: %d", pid)
	return nil
}
