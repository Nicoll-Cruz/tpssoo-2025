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

	globals.MutexIO.Lock()
	defer globals.MutexIO.Unlock()

	/*globals.DispositivosIO[data.NombreIO] = append(globals.DispositivosIO[data.NombreIO], &globals.DispositivoIO{
		Nombre:     data.NombreIO,
		IP:         data.IP,
		PUERTO:     data.Puerto,
		Disponible: true,
		Ejecutando: nil,
		ColaEspera: []*globals.SolicitudIO{},
	})*/

	id := globals.ID_IO

	/* globals.DispositivosIO[data.NombreIO] = append(globals.DispositivosIO[data.NombreIO], {
		Nombre:     data.NombreIO,
		Dispositivos: []*globals.DispositivoIO{},
		ColaEspera: []*globals.SolicitudIO{},
	}) */

	_, existe := globals.DispositivosIO[data.NombreIO]
	if !existe {
		globals.DispositivosIO[data.NombreIO] = &globals.DispositivosIOColas{
			Nombre:     data.NombreIO,
			Dispositivos: []*globals.DispositivoIO{},
			ColaEspera: []*globals.SolicitudIO{},
		}
	}

	globals.DispositivosIO[data.NombreIO].Dispositivos = append(globals.DispositivosIO[data.NombreIO].Dispositivos, &globals.DispositivoIO{
		ID:         id, // Asignar un ID único al dispositivo IO
		Nombre:     data.NombreIO,
		IP:         data.IP,
		PUERTO:     data.Puerto,
		Disponible: true,
		Ejecutando: nil,
	})
	

	// Incrementar el ID para el próximo dispositivo
	globals.ID_IO++
	
	respuesta := struct {
		IO_ID  int `json:"IO_ID"`
	}{IO_ID: id}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
	
	slog.Debug(fmt.Sprintf("Se conectó dispositivo IO: %s (%s)", data.NombreIO, data.IP))

}

func EnviarIO(ioDispositivo *globals.DispositivoIO, solicitud *globals.SolicitudIO) {

	var body struct {
		PID      int `json:"pid"`
		TiempoIO int `json:"tiempo_io"`
	}

	body.PID = solicitud.Proceso.PID
	body.TiempoIO = solicitud.Tiempo

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		slog.Error(fmt.Sprintf("Error serializando mensaje a IO: %v", err))
		FinalizarProceso(solicitud.Proceso)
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
		FinalizarProceso(solicitud.Proceso)
		ioDispositivo.Ejecutando = nil
		return
	}

	slog.Debug(fmt.Sprintf("Respuesta IO: %s", string(respBody)))
}

/*
func ManejarRespuestaIO(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Nombre string
		Motivo string // "FIN_IO" o "DESCONECTADO"
	}
	json.NewDecoder(r.Body).Decode(&data)

	globals.MutexIO.Lock()

	instancias, existe := globals.DispositivosIO[data.Nombre]
	if !existe || len(instancias) == 0 {
		slog.Warn(fmt.Sprintf("Respuesta IO - Dispositivo '%s' no encontrado", data.Nombre))
		http.Error(w, "Dispositivo no registrado", http.StatusNotFound)
		return
	}

	for _, ioDispositivo := range instancias {
		if ioDispositivo == nil || ioDispositivo.Ejecutando == nil || ioDispositivo.Ejecutando.Proceso == nil {
			continue
		}

		proc := ioDispositivo.Ejecutando.Proceso

		switch data.Motivo {
		case "FIN_IO":
			if proc.EstadoActual == globals.Blocked {

				CambiarEstadoProceso(proc, globals.Ready)

			} else if proc.EstadoActual == globals.SuspBlocked {

				CambiarEstadoProceso(proc, globals.SuspReady)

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
			FinalizarProceso(ioDispositivo.Ejecutando.Proceso)
			for _, solicitud := range ioDispositivo.ColaEspera {
				FinalizarProceso(solicitud.Proceso)
			}
			ioDispositivo.ColaEspera = nil
			ioDispositivo.Ejecutando = nil
			ioDispositivo.Disponible = false

			slog.Warn(fmt.Sprintf("Dispositivo IO '%s' desconectado", ioDispositivo.Nombre))
		}
	}
}

*/

func ManejarRespuestaIO(w http.ResponseWriter, r *http.Request) {
	var data struct {
		ID     int    `json:"id"` // ID del dispositivo IO
		Nombre string `json:"nombre"`
		Motivo string `json:"motivo"` // "FIN_IO" o "DESCONECTADO"
	}
	json.NewDecoder(r.Body).Decode(&data)

	globals.MutexIO.Lock()

	tipoDispositivo, existe := globals.DispositivosIO[data.Nombre]
	if !existe || len(tipoDispositivo.Dispositivos) == 0 {
		globals.MutexIO.Unlock()
		slog.Warn(fmt.Sprintf("Respuesta IO - Dispositivo '%s' no encontrado", data.Nombre))
		http.Error(w, "Dispositivo no registrado", http.StatusNotFound)
		return
	}

	var procesoADesbloquear *globals.PCB
	var nuevoEstado globals.Estado
	//var nombreDispositivo string

	instancias := tipoDispositivo.Dispositivos

	// Buscar la instancia específica por ID
	var ioDispositivo *globals.DispositivoIO
	for _, instancia := range instancias {
		if instancia.ID == data.ID {
			ioDispositivo = instancia
			break
		}
	}

	proceso := ioDispositivo.Ejecutando.Proceso

	switch data.Motivo {
	case "FIN_IO":

		// Determinar nuevo estado sin cambiar aún
		if proceso.EstadoActual == globals.Blocked {
			procesoADesbloquear = proceso
			nuevoEstado = globals.Ready
		} else if proceso.EstadoActual == globals.SuspBlocked {
			procesoADesbloquear = proceso
			nuevoEstado = globals.SuspReady
		}

		if len(tipoDispositivo.ColaEspera) > 0 {
			siguiente := tipoDispositivo.ColaEspera[0]
			tipoDispositivo.ColaEspera = tipoDispositivo.ColaEspera[1:]
			ioDispositivo.Ejecutando = siguiente
			slog.Debug("Enviando a IO por FIN_IO")
			go EnviarIO(ioDispositivo, siguiente)
		} else {
			ioDispositivo.Ejecutando = nil
			ioDispositivo.Disponible = true
		}

	case "DESCONECTADO":
		if proceso != nil {
			FinalizarProceso(proceso)
		} else {
			slog.Debug("No hay proceso utilizando el dispositivo IO")
		}

		for i, disp := range tipoDispositivo.Dispositivos {
			if disp.ID == ioDispositivo.ID {
				tipoDispositivo.Dispositivos = append(tipoDispositivo.Dispositivos[:i], tipoDispositivo.Dispositivos[i+1:]...)
				slog.Debug(fmt.Sprintf("Dispostivo IO ID: %d eliminado", ioDispositivo.ID))
				return
			}
		}

		if len(tipoDispositivo.Dispositivos) == 0{ //&& len(tipoDispositivo.ColaEspera) > 0 {

			for _, solicitud := range tipoDispositivo.ColaEspera {
				FinalizarProceso(solicitud.Proceso)
			}

			delete(globals.DispositivosIO, data.Nombre)
			slog.Debug(fmt.Sprintf("Dispositivo IO '%s' eliminado de la lista", data.Nombre))
			globals.MutexIO.Unlock()
			return
		}

		ioDispositivo.Ejecutando = nil
		ioDispositivo.Disponible = false //False: no esta disponible

		slog.Warn(fmt.Sprintf("Dispositivo IO '%s' desconectado", ioDispositivo.Nombre))
	}

	/*
		for _, ioDispositivo := range instancias {
			if ioDispositivo == nil || ioDispositivo.Ejecutando == nil || ioDispositivo.Ejecutando.Proceso == nil {
				continue
			}

			proc := ioDispositivo.Ejecutando.Proceso

			switch data.Motivo {
			case "FIN_IO":
				// Determinar nuevo estado sin cambiar aún
				if proc.EstadoActual == globals.Blocked {
					procesoADesbloquear = proc
					nuevoEstado = globals.Ready
				} else if proc.EstadoActual == globals.SuspBlocked {
					procesoADesbloquear = proc
					nuevoEstado = globals.SuspReady
				}

				nombreDispositivo = ioDispositivo.Nombre

				// Manejar cola de espera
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
				FinalizarProceso(ioDispositivo.Ejecutando.Proceso)
				for _, solicitud := range ioDispositivo.ColaEspera {
					FinalizarProceso(solicitud.Proceso)
				}

				ioDispositivo.ColaEspera = nil
				ioDispositivo.Ejecutando = nil
				ioDispositivo.Disponible = false //False: no esta disponible

				slog.Warn(fmt.Sprintf("Dispositivo IO '%s' desconectado", ioDispositivo.Nombre))
			}
		}
	*/
	// Liberar MutexIO ANTES de cambiar estado
	globals.MutexIO.Unlock()

	// Cambiar estado del proceso fuera del MutexIO
	if procesoADesbloquear != nil {
		CambiarEstadoProceso(procesoADesbloquear, nuevoEstado)
		slog.Info(fmt.Sprintf("## (<%d>) finalizó IO en %s y pasa a READY/SUSP READY", procesoADesbloquear.PID, tipoDispositivo.Nombre))
	}
}
