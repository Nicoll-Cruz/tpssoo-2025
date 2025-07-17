package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"net/http"
	"strconv"
)

func ManejoSyscalls(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID         int
		Instruccion string
		Parametros  []string
	}
	json.NewDecoder(r.Body).Decode(&req)

	slog.Info(fmt.Sprintf("Syscall recibida - PID: %d | Instrucción: %s", req.PID, req.Instruccion))

	switch req.Instruccion {
	case "INIT_PROC":
		InitProc(req.PID, req.Parametros)
	case "EXIT":
		Exit(req.PID)
	case "IO":
		IO(req.PID, req.Parametros)
	case "DUMP_MEMORY":
		DumpMemory(req.PID)
	default:
		slog.Warn("Syscall desconocida")
	}
}

// PROCESOS //

func InitProc(pid int, parametros []string) {
	if len(parametros) < 2 {
		slog.Warn(fmt.Sprintf("## (%d) - INIT_PROC - parámetros insuficientes", pid))
		return
	}

	nombreArchivo := parametros[0]
	tamanio, err := strconv.Atoi(parametros[1])
	if err != nil {
		slog.Warn(fmt.Sprintf("## (%d) - INIT_PROC - error al parsear tamaño", pid))
		return
	}

	globals.MutexColas.Lock()
	defer globals.MutexColas.Unlock()

	CrearProceso(pid, tamanio, nombreArchivo)
	//globals.ProcesosNew.Procesos = append(globals.ProcesosNew.Procesos, proceso)

	slog.Info(fmt.Sprintf("## (%d) Se crea el proceso - Estado: NEW", pid))

	// Intento inmediato de ingreso a READY si hay memoria disponible
	IntentarInicializarProcesos()
}

func Exit(pid int) {
	proceso := BuscarPCB(pid)
	if proceso == nil {
		slog.Warn("EXIT - Proceso no encontrado")
		return
	}

	FinalizarProceso(proceso)
}

// MEMORIA //
func DumpMemory(pid int) {
	proceso := BuscarPCB(pid)
	if proceso == nil {
		slog.Warn("DUMP_MEMORY - Proceso no encontrado")
		return
	}

	globals.MutexColas.Lock()
	CambiarEstadoProceso(proceso, globals.Blocked)
	//QuitarDeColaPorPID(pid)
	//ActualizarMetricasYCambiarEstado(proceso, globals.Blocked)
	//globals.ProcesosBlocked.Procesos = append(globals.ProcesosBlocked.Procesos, proceso)
	globals.MutexColas.Unlock()

	go func() {
		body := map[string]int{"PID": pid}
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			slog.Error(fmt.Sprintf("Error serializando mensaje dump: %v", err))
			Exit(pid)
			return
		}

		respBody, err := general.EnviarMensaje(
			globals.ServerConfig.Ip_memory,
			globals.ServerConfig.Port_memory,
			bodyBytes,
			"memoryDump",
		)
		if err != nil {
			slog.Error(fmt.Sprintf("Error al enviar dump a Memoria: %v", err))
			Exit(pid)
			return
		}

		slog.Debug(fmt.Sprintf("Respuesta dump memoria: %s", string(respBody)))

		globals.MutexColas.Lock()
		// Desbloqueo del proceso
		CambiarEstadoProceso(proceso, globals.Ready)
		//QuitarDeColaPorPID(pid)
		//ActualizarMetricasYCambiarEstado(proceso, globals.Ready)
		//globals.ProcesosReady.Procesos = append(globals.ProcesosReady.Procesos, proceso)
		globals.MutexColas.Unlock()

		slog.Info(fmt.Sprintf("DUMP_MEMORY OK - PID %d desbloqueado", pid))
	}()
}

// IO //

func IO(pid int, parametros []string) {
	nombreIO := parametros[0]
	tiempo, _ := strconv.Atoi(parametros[1])

	ioDispositivo, existe := globals.DispositivosIO[nombreIO]
	proceso := BuscarPCB(pid)

	if !existe {
		slog.Warn(fmt.Sprintf("IO - Dispositivo '%s' inexistente → EXIT", nombreIO))
		Exit(pid)
		return
	}

	globals.MutexColas.Lock()

	CambiarEstadoProceso(proceso, globals.Blocked)
	globals.MutexColas.Unlock()
	//QuitarDeColaPorPID(pid)
	//ActualizarMetricasYCambiarEstado(proceso, globals.Blocked)

	solicitud := &globals.SolicitudIO{Proceso: proceso, Tiempo: tiempo}
	ioDispositivo.ColaEspera = append(ioDispositivo.ColaEspera, solicitud)

	slog.Info(fmt.Sprintf("## (%d) - Bloqueado por IO: %s", pid, nombreIO))

	if ioDispositivo.Libres > 0 {
		ioDispositivo.Libres--
		ioDispositivo.Ejecutando = solicitud
		go EnviarIO(ioDispositivo, solicitud)
	}
}

