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
		PID         int      `json:"pid"`
		Instruccion string   `json:"instruccion"`
		Parametros  []string `json:"parametros"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	slog.Info(fmt.Sprintf("## (<%d>) - Solicitó syscall : <%s>", req.PID, req.Instruccion))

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

// Esta mal pid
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

	CrearProceso(tamanio, nombreArchivo)

	//slog.Info(fmt.Sprintf("## (%d) Se crea el proceso - Estado: NEW", proceso.PID))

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
		globals.MutexColas.Unlock()

		slog.Info(fmt.Sprintf("DUMP_MEMORY OK - PID %d desbloqueado", pid))
	}()
}

// IO //

/*func IO(pid int, parametros []string) {
	nombreIO := parametros[0]
	tiempo, _ := strconv.Atoi(parametros[1])

	ioDispositivo, existe := globals.DispositivosIO[nombreIO]

	globals.MutexIO.Lock()
	defer globals.MutexIO.Unlock()

	globals.MutexColas.Lock()
	proceso := BuscarPCB(pid)
	globals.MutexColas.Unlock()

	if !existe {
		slog.Warn(fmt.Sprintf("IO - Dispositivo '%s' inexistente → EXIT", nombreIO))
		Exit(pid)
		return
	}

	globals.MutexColas.Lock()
	CambiarEstadoProceso(proceso, globals.Blocked)
	globals.MutexColas.Unlock()

	solicitud := &globals.SolicitudIO{Proceso: proceso, Tiempo: tiempo}
	ioDispositivo.ColaEspera = append(ioDispositivo.ColaEspera, solicitud)

	slog.Info(fmt.Sprintf("## (<%d>) - Bloqueado por IO: <%s>", pid, nombreIO))

	if ioDispositivo.Ejecutando == nil && len(ioDispositivo.ColaEspera) > 0 {
		siguiente := ioDispositivo.ColaEspera[0]
		ioDispositivo.ColaEspera = ioDispositivo.ColaEspera[1:]
		ioDispositivo.Ejecutando = siguiente
		go EnviarIO(ioDispositivo, siguiente)
	}
}*/

func IO(pid int, parametros []string) {
	nombreIO := parametros[0]
	tiempo, _ := strconv.Atoi(parametros[1])

	// Buscar la lista de instancias
	instancias, existe := globals.DispositivosIO[nombreIO]
	if !existe || len(instancias) == 0 {
		slog.Warn(fmt.Sprintf("IO - Dispositivo '%s' inexistente → EXIT", nombreIO))
		Exit(pid)
		return
	}

	globals.MutexColas.Lock()
	proceso := BuscarPCB(pid)
	CambiarEstadoProceso(proceso, globals.Blocked)
	globals.MutexColas.Unlock()

	// Crear solicitud IO
	solicitud := &globals.SolicitudIO{Proceso: proceso, Tiempo: tiempo}

	globals.MutexIO.Lock()
	defer globals.MutexIO.Unlock()

	// Buscar una instancia disponible
	for _, ioDispositivo := range instancias {
		if ioDispositivo.Disponible && ioDispositivo.Ejecutando == nil {
			// Asignar la solicitud directamente
			ioDispositivo.Ejecutando = solicitud
			ioDispositivo.Disponible = false
			go EnviarIO(ioDispositivo, solicitud)

			slog.Info(fmt.Sprintf("## (%d) - IO asignado directamente a '%s'", pid, nombreIO))
			return
		}
	}

	// No hay instancia libre, encolar
	instancias[0].ColaEspera = append(instancias[0].ColaEspera, solicitud)
	slog.Info(fmt.Sprintf("## (%d) - Bloqueado por IO: <%s> (en cola)", pid, nombreIO))
}
