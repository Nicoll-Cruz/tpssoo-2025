package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"net/http"
)

////////////////////////* COMUNICACION *////////////////////////

func RecibirEntradasSalidas(w http.ResponseWriter, r *http.Request) {
	var data struct {
		NombreIO string `json:"nombre"`
		IP       string `json:"ip"`
		Puerto   int    `json:"puerto"`
	}

	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Formato inválido", http.StatusBadRequest)
		return
	}

	// Registrar el dispositivo en globals
	globals.DispositivosIO[data.NombreIO] = append(globals.DispositivosIO[data.NombreIO], &globals.DispositivoIO{
		Nombre:     data.NombreIO,
		IP:         data.IP,
		PUERTO:     data.Puerto,
		Disponible: true,
		Ejecutando: nil,
		ColaEspera: []*globals.SolicitudIO{},
	})

	/*globals.DispositivosIO[data.NombreIO] = &globals.DispositivoIO{
		Nombre: data.NombreIO,
		//URL:        fmt.Sprintf("%s:%d", data.IP, data.Puerto),
		IP:         data.IP,
		PUERTO:     data.Puerto,
		Libres:     1, // Por ejemplo
		Ejecutando: nil,
		ColaEspera: []*globals.SolicitudIO{},
	}*/

	slog.Debug(fmt.Sprintf("Se conectó dispositivo IO: %s (%s)", data.NombreIO, data.IP))
	w.WriteHeader(http.StatusOK)
}

func EnviarIO(ioDispositivo *globals.DispositivoIO, solicitud *globals.SolicitudIO) {
	body := map[string]interface{}{
		"PID":    solicitud.Proceso.PID,
		"Tiempo": solicitud.Tiempo,
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		slog.Error(fmt.Sprintf("Error serializando mensaje a IO: %v", err))
		Exit(solicitud.Proceso.PID)
		ioDispositivo.Ejecutando = nil
		return
	}

	respBody, err := general.EnviarMensaje(
		ioDispositivo.IP,
		ioDispositivo.PUERTO,
		bodyBytes,
		"IORequest",
	)

	if err != nil {
		slog.Error(fmt.Sprintf("Error al enviar a IO: %v", err))
		Exit(solicitud.Proceso.PID)
		ioDispositivo.Ejecutando = nil
		return
	}

	slog.Debug(fmt.Sprintf("Respuesta IO: %s", string(respBody)))
}

/*func ManejarRespuestaIO(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Nombre string
		Motivo string // "FIN_IO" o "DESCONECTADO"
	}
	json.NewDecoder(r.Body).Decode(&data)

	ioDispositivo := globals.DispositivosIO[data.Nombre]

	globals.MutexIO.Lock()
	defer globals.MutexIO.Unlock()

	if data.Motivo == "FIN_IO" { // creo que mejor un switch, no cambia nada
		// Desbloquear proceso ejecutando
		proc := ioDispositivo.Ejecutando.Proceso

		if proc.EstadoActual == globals.Blocked {

			globals.MutexColas.Lock()
			CambiarEstadoProceso(proc, globals.Ready)
			globals.MutexColas.Unlock()

		} else if proc.EstadoActual == globals.SuspBlocked {

			globals.MutexColas.Lock()
			CambiarEstadoProceso(proc, globals.SuspReady)
			globals.MutexColas.Unlock()

		}

		// Verificar si hay más procesos esperando
		if len(ioDispositivo.ColaEspera) > 0 {
			siguiente := ioDispositivo.ColaEspera[0]
			ioDispositivo.ColaEspera = ioDispositivo.ColaEspera[1:]
			ioDispositivo.Ejecutando = siguiente
			go EnviarIO(ioDispositivo, siguiente)

		}
		ioDispositivo.Ejecutando = nil

		slog.Info(fmt.Sprintf("## (<%d>) finalizó IO y pasa a READY", proc.PID))

	} else if data.Motivo == "DESCONECTADO" {
		// El proceso actual debe ir a EXIT
		Exit(ioDispositivo.Ejecutando.Proceso.PID)

		// Encolar error para los demás si no hay instancias
		for _, p := range ioDispositivo.ColaEspera {
			Exit(p.Proceso.PID)
		}
		ioDispositivo.ColaEspera = nil
	}
}*/

func ManejarRespuestaIO(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Nombre string
		Motivo string // "FIN_IO" o "DESCONECTADO"
	}
	json.NewDecoder(r.Body).Decode(&data)

	instancias, existe := globals.DispositivosIO[data.Nombre]
	if !existe || len(instancias) == 0 {
		slog.Warn(fmt.Sprintf("Respuesta IO - Dispositivo '%s' no encontrado", data.Nombre))
		http.Error(w, "Dispositivo no registrado", http.StatusNotFound)
		return
	}

	globals.MutexIO.Lock()
	defer globals.MutexIO.Unlock()

	for _, ioDispositivo := range instancias {
		if ioDispositivo == nil || ioDispositivo.Ejecutando == nil || ioDispositivo.Ejecutando.Proceso == nil {
			continue
		}

		proc := ioDispositivo.Ejecutando.Proceso

		switch data.Motivo {
		case "FIN_IO":
			if proc.EstadoActual == globals.Blocked {
				globals.MutexColas.Lock()
				CambiarEstadoProceso(proc, globals.Ready)
				globals.MutexColas.Unlock()
			} else if proc.EstadoActual == globals.SuspBlocked {
				globals.MutexColas.Lock()
				CambiarEstadoProceso(proc, globals.SuspReady)
				globals.MutexColas.Unlock()
			}

			slog.Info(fmt.Sprintf("## (%d) finalizó IO en %s y pasa a READY", proc.PID, ioDispositivo.Nombre))

			if len(ioDispositivo.ColaEspera) > 0 {
				siguiente := ioDispositivo.ColaEspera[0]
				ioDispositivo.ColaEspera = ioDispositivo.ColaEspera[1:]
				ioDispositivo.Ejecutando = siguiente
				go EnviarIO(ioDispositivo, siguiente)
			} else {
				ioDispositivo.Ejecutando = nil
				ioDispositivo.Disponible = true
			}

		case "DESCONECTADO":
			Exit(ioDispositivo.Ejecutando.Proceso.PID)
			for _, solicitud := range ioDispositivo.ColaEspera {
				Exit(solicitud.Proceso.PID)
			}
			ioDispositivo.ColaEspera = nil
			ioDispositivo.Ejecutando = nil
			ioDispositivo.Disponible = false

			slog.Warn(fmt.Sprintf("Dispositivo IO '%s' desconectado", ioDispositivo.Nombre))
		}
	}
}
