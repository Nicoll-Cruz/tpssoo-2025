package utils

import (
	//"net/http"
	"bytes"
	"cpu/globals"
	"general"
	"log"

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

func SyscallIO(p globals.PedidoDeInstruccion, instruccion string, parametros []string) {
	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/io", ip, port)

	payload := map[string]interface{}{
		"pid":         p.PID,
		"instruccion": instruccion,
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

	slog.Info("Syscall IO enviada al Kernel", "PID", p.PID, "dispositivo", parametros[0], "tiempo", parametros[1])
}

func SyscallInitProc(pidLlamador int, instruccion string, parametros []string) {
	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/init_proc", ip, port)

	payload := map[string]interface{}{
		"pid_llamador": pidLlamador,
		"instruccion":  instruccion,
		"tamanio":      parametros,
	}

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al enviar INIT_PROC al Kernel", "error", err)
		return
	}
	defer resp.Body.Close()

	slog.Info("Syscall INIT_PROC enviada", "pid_llamador", pidLlamador, "instruccion", instruccion, "nombre", parametros[0], "tamanio", parametros[1])
}

// le solicita a la memoria, junto al PID que lo solicitó, que haga un Dump del proceso
func SyscallDumpMemory(pid int, instruccion string, parametros []string) {
	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/dump_memory", ip, port)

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
	slog.Info("Syscall DUMP_MEMORY solicitada", "PID", pid, "INSTRUCCION", instruccion)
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
	resp, err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "procesoFinalizado")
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
