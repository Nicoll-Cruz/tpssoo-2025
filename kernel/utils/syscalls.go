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
			"dump",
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
		go EnviarIO(nombreIO, solicitud)
	}
}

func ManejarRespuestaIO(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Nombre string
		Motivo string // "FIN_IO" o "DESCONECTADO"
	}
	json.NewDecoder(r.Body).Decode(&data)

	ioDispositivo := globals.DispositivosIO[data.Nombre]

	if data.Motivo == "FIN_IO" { // creo que mejor un switch, no cambia nada
		// Desbloquear proceso ejecutando
		proc := ioDispositivo.Ejecutando.Proceso

		globals.MutexColas.Lock()
		CambiarEstadoProceso(proc, globals.Ready)
		//ActualizarMetricasYCambiarEstado(proc, globals.Ready)
		//globals.ProcesosReady.Procesos = append(globals.ProcesosReady.Procesos, proc)
		globals.MutexColas.Unlock()

		// Verificar si hay más procesos esperando
		if len(ioDispositivo.ColaEspera) > 0 {
			siguiente := ioDispositivo.ColaEspera[0]
			ioDispositivo.ColaEspera = ioDispositivo.ColaEspera[1:]
			go EnviarIO(data.Nombre, siguiente)
		} else {
			ioDispositivo.Libres++
		}
		ioDispositivo.Ejecutando = nil

		slog.Info(fmt.Sprintf("## (%d) finalizó IO y pasa a READY", proc.PID))

	} else if data.Motivo == "DESCONECTADO" {
		// El proceso actual debe ir a EXIT
		Exit(ioDispositivo.Ejecutando.Proceso.PID)

		// Encolar error para los demás si no hay instancias
		if ioDispositivo.Libres == 0 {
			for _, p := range ioDispositivo.ColaEspera {
				Exit(p.Proceso.PID)
			}
			ioDispositivo.ColaEspera = nil
		}
	}
}
